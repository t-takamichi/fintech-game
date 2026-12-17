package service

import (
	"context"
	"errors"
	"strconv"

	"github/t-takamichi/fintech-game/backend/bank/internal/domain"
	"github/t-takamichi/fintech-game/backend/bank/internal/entity"
	repository "github/t-takamichi/fintech-game/backend/bank/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AccountService interface {
	GetAccountStatus(ctx context.Context, subjectID string) (domain.AccountStatus, *domain.BankAccountError)
	CreateAccount(ctx context.Context, subjectID string, initialScore int) (domain.Account, *domain.BankAccountError)
	InitializeAccount(ctx context.Context, subjectID string, idempotencyKey *uuid.UUID) (domain.Account, *domain.BankAccountError)
	GetAccountHistory(ctx context.Context, subjectID string) ([]domain.Transaction, *domain.BankAccountError)
	MarkAsPrinted(ctx context.Context, subjectID string, ids []int64) *domain.BankAccountError
	SettleAccount(ctx context.Context, subjectID string) (domain.Account, *domain.BankAccountError)
	RestartAccount(ctx context.Context, subjectID string, initialScore int) (domain.Account, *domain.BankAccountError)
	ExecuteTransaction(ctx context.Context, subjectID string, amount int64, txType string, desc string, idempotencyKey *uuid.UUID) (domain.Account, *domain.BankAccountError)
	ApplyInterestBatch(ctx context.Context) *domain.BankAccountError
	AdvanceTurnBatch(ctx context.Context) *domain.BankAccountError
	ReconcileAccountsBatch(ctx context.Context) ([]uuid.UUID, *domain.BankAccountError)
}

type accountService struct {
	accountRepository        repository.AccountRepository
	accountBalanceRepository repository.AccountBalanceRepository
	transactionRepository    repository.TransactionRepository
	db                       *gorm.DB
	uuidGenerator            func() uuid.UUID
}

func NewAccountService(r repository.AccountRepository, b repository.AccountBalanceRepository, t repository.TransactionRepository, db *gorm.DB) AccountService {
	return &accountService{
		accountRepository:        r,
		accountBalanceRepository: b,
		transactionRepository:    t,
		db:                       db,
		uuidGenerator:            uuid.New,
	}
}

func (s *accountService) withTx(ctx context.Context, fn func(tx *gorm.DB) error) *domain.BankAccountError {
	err := s.db.WithContext(ctx).Transaction(fn)
	if err != nil {
		var berr *domain.BankAccountError
		if errors.As(err, &berr) {
			return berr
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.NewBankAccountError(domain.ErrorTypeNotFound, "resource not found")
		}
		return domain.NewBankAccountError(domain.ErrorTypeInconsistent, err.Error())
	}
	return nil
}

func (s *accountService) getMasterForUpdate(ctx context.Context, tx *gorm.DB, subjectID string) (*entity.AccountMaster, error) {
	master, err := s.accountRepository.GetMasterForUpdateTx(ctx, tx, subjectID)
	if err != nil {
		return nil, err
	}
	if master == nil {
		return nil, domain.NewBankAccountError(domain.ErrorTypeNotFound, "account not found")
	}
	if master.AccountBalance == nil {
		return nil, domain.NewBankAccountError(domain.ErrorTypeInconsistent, "account balance is nil")
	}
	return master, nil
}

func (s *accountService) checkIdempotency(ctx context.Context, tx *gorm.DB, key *uuid.UUID) (bool, error) {
	if key == nil {
		return false, nil
	}
	exist, err := s.transactionRepository.GetTransactionByIdempotencyKeyTx(ctx, tx, *key)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return exist != nil, nil
}

func (s *accountService) GetAccountStatus(ctx context.Context, subjectID string) (domain.AccountStatus, *domain.BankAccountError) {
	m, err := s.accountRepository.GetMasterByID(ctx, subjectID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.AccountStatus{}, domain.NewBankAccountError(domain.ErrorTypeNotFound, "account not found")
		}
		return domain.AccountStatus{}, domain.NewBankAccountError(domain.ErrorTypeInconsistent, err.Error())
	}
	if m == nil || m.AccountBalance == nil {
		return domain.AccountStatus{}, domain.NewBankAccountError(domain.ErrorTypeInconsistent, "invalid account state")
	}
	return toDomainAccountStatus(m), nil
}

func (s *accountService) CreateAccount(ctx context.Context, subjectID string, initialScore int) (domain.Account, *domain.BankAccountError) {
	if subjectID == "" {
		return domain.Account{}, domain.NewBankAccountError(domain.ErrorTypeInconsistent, "subject_id is required")
	}
	if initialScore < 1 || initialScore > 10 {
		return domain.Account{}, domain.NewBankAccountError(domain.ErrorTypeInconsistent, "initial_score must be between 1 and 10")
	}

	existing, verr := s.accountRepository.GetMasterByID(ctx, subjectID)
	if verr == nil && existing != nil {
		return domain.Account{}, domain.NewBankAccountError(domain.ErrorTypeAlreadyExists, "account already exists")
	}
	if verr != nil && !errors.Is(verr, gorm.ErrRecordNotFound) {
		return domain.Account{}, domain.NewBankAccountError(domain.ErrorTypeInconsistent, verr.Error())
	}

	id := s.uuidGenerator()
	master := &entity.AccountMaster{UserID: id, SubjectID: subjectID, CreditScore: initialScore, IsFrozen: false, CurrentTurn: 0}
	balance := &entity.AccountBalance{UserID: id, Balance: 0, LoanPrincipal: 0}

	err := s.withTx(ctx, func(tx *gorm.DB) error {
		if _, err := s.accountRepository.CreateMasterTx(ctx, tx, master); err != nil {
			return err
		}
		if _, err := s.accountBalanceRepository.CreateAccountBalanceTx(ctx, tx, balance); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return domain.Account{}, err
	}

	master.AccountBalance = balance
	return toDomainAccount(master), nil
}

func (s *accountService) InitializeAccount(ctx context.Context, subjectID string, idempotencyKey *uuid.UUID) (domain.Account, *domain.BankAccountError) {
	var master *entity.AccountMaster
	err := s.withTx(ctx, func(tx *gorm.DB) error {
		var err error
		master, err = s.getMasterForUpdate(ctx, tx, subjectID)
		if err != nil {
			return err
		}

		if duplicate, err := s.checkIdempotency(ctx, tx, idempotencyKey); err != nil {
			return err
		} else if duplicate {
			return nil
		}

		if master.AccountBalance.LoanPrincipal > 0 {
			return domain.NewBankAccountError(domain.ErrorTypeAlreadyExists, "account already initialized with loan")
		}

		loanAmount := int64(1000000)
		master.AccountBalance.Balance += loanAmount
		master.AccountBalance.LoanPrincipal += loanAmount

		if _, err := s.accountBalanceRepository.UpdateAccountBalanceTx(ctx, tx, master.AccountBalance); err != nil {
			return err
		}

		t := &entity.Transaction{
			UserID:         master.UserID,
			Type:           "LOAN",
			Amount:         loanAmount,
			BalanceAfter:   master.AccountBalance.Balance,
			Description:    "初期ローン",
			IsPrinted:      false,
			IdempotencyKey: idempotencyKey,
		}
		if _, err := s.transactionRepository.CreateTransactionTx(ctx, tx, t); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return domain.Account{}, err
	}

	return toDomainAccount(master), nil
}

func (s *accountService) GetAccountHistory(ctx context.Context, subjectID string) ([]domain.Transaction, *domain.BankAccountError) {
	master, err := s.accountRepository.GetMasterByID(ctx, subjectID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewBankAccountError(domain.ErrorTypeNotFound, "account not found")
		}
		return nil, domain.NewBankAccountError(domain.ErrorTypeInconsistent, err.Error())
	}
	if master == nil {
		return nil, domain.NewBankAccountError(domain.ErrorTypeInconsistent, "account master is nil")
	}

	list, err := s.transactionRepository.GetTransactionsByUserID(ctx, master.UserID)
	if err != nil {
		return nil, domain.NewBankAccountError(domain.ErrorTypeInconsistent, err.Error())
	}

	return toDomainTransactions(list), nil
}

func (s *accountService) MarkAsPrinted(ctx context.Context, subjectID string, ids []int64) *domain.BankAccountError {
	_, err := s.accountRepository.GetMasterByID(ctx, subjectID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.NewBankAccountError(domain.ErrorTypeNotFound, "account not found")
		}
		return domain.NewBankAccountError(domain.ErrorTypeInconsistent, err.Error())
	}

	return s.withTx(ctx, func(tx *gorm.DB) error {
		return s.transactionRepository.MarkAsPrintedTx(ctx, tx, ids)
	})
}

func (s *accountService) SettleAccount(ctx context.Context, subjectID string) (domain.Account, *domain.BankAccountError) {
	var master *entity.AccountMaster
	err := s.withTx(ctx, func(tx *gorm.DB) error {
		var err error
		master, err = s.getMasterForUpdate(ctx, tx, subjectID)
		if err != nil {
			return err
		}

		ns := uuid.MustParse("00000000-0000-0000-0000-000000000000")
		data := master.UserID.String() + "-settle-turn-" + strconv.Itoa(master.CurrentTurn)
		idempKey := uuid.NewSHA1(ns, []byte(data))

		duplicate, err := s.checkIdempotency(ctx, tx, &idempKey)
		if err != nil {
			return err
		}
		if duplicate {
			return nil
		}

		netAsset := master.AccountBalance.Balance - master.AccountBalance.LoanPrincipal
		score := master.CreditScore
		if netAsset >= 0 {
			score++
		} else {
			score -= 2
		}
		master.CreditScore = max(1, min(10, score))
		master.IsFrozen = (master.CreditScore <= 1)

		if _, err := s.accountRepository.UpdateMasterTx(ctx, tx, master); err != nil {
			return err
		}

		t := &entity.Transaction{
			UserID:         master.UserID,
			Type:           "SETTLE",
			Amount:         0,
			BalanceAfter:   master.AccountBalance.Balance,
			Description:    "最終精算",
			IsPrinted:      false,
			IdempotencyKey: &idempKey,
		}
		if _, err := s.transactionRepository.CreateTransactionTx(ctx, tx, t); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return domain.Account{}, err
	}

	return toDomainAccount(master), nil
}

func (s *accountService) ExecuteTransaction(ctx context.Context, subjectID string, amount int64, txType string, desc string, idempotencyKey *uuid.UUID) (domain.Account, *domain.BankAccountError) {
	var master *entity.AccountMaster
	err := s.withTx(ctx, func(tx *gorm.DB) error {
		var err error
		master, err = s.getMasterForUpdate(ctx, tx, subjectID)
		if err != nil {
			return err
		}
		if master.IsFrozen {
			return domain.NewBankAccountError(domain.ErrorTypeInconsistent, "account is frozen")
		}

		if duplicate, err := s.checkIdempotency(ctx, tx, idempotencyKey); err != nil {
			return err
		} else if duplicate {
			return nil
		}

		actualAmount := amount
		actualTxType := txType
		if txType == "REPAYMENT" {
			repayAmount := min(-amount, master.AccountBalance.LoanPrincipal)
			master.AccountBalance.Balance -= repayAmount
			master.AccountBalance.LoanPrincipal -= repayAmount
			actualAmount = -repayAmount
			actualTxType = "LOAN"
		} else {
			master.AccountBalance.Balance += amount
		}

		if _, err := s.accountBalanceRepository.UpdateAccountBalanceTx(ctx, tx, master.AccountBalance); err != nil {
			return err
		}

		t := &entity.Transaction{
			UserID:         master.UserID,
			Type:           actualTxType,
			Amount:         actualAmount,
			BalanceAfter:   master.AccountBalance.Balance,
			Description:    desc,
			IsPrinted:      false,
			IdempotencyKey: idempotencyKey,
		}
		if _, err := s.transactionRepository.CreateTransactionTx(ctx, tx, t); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return domain.Account{}, err
	}

	return toDomainAccount(master), nil
}

func (s *accountService) ApplyInterestBatch(ctx context.Context) *domain.BankAccountError {
	limit := 100
	offset := 0
	ns := uuid.MustParse("00000000-0000-0000-0000-000000000000")

	for {
		masters, err := s.accountRepository.GetMastersPage(ctx, limit, offset)
		if err != nil {
			return domain.NewBankAccountError(domain.ErrorTypeInconsistent, err.Error())
		}
		if len(masters) == 0 {
			break
		}

		berr := s.withTx(ctx, func(tx *gorm.DB) error {
			for i := range masters {
				if err := s.applyInterest(ctx, tx, &masters[i], ns); err != nil {
					return err
				}
			}
			return nil
		})
		if berr != nil {
			return berr
		}

		if len(masters) < limit {
			break
		}
		offset += limit
	}

	return nil
}

func (s *accountService) applyInterest(ctx context.Context, tx *gorm.DB, m *entity.AccountMaster, ns uuid.UUID) error {
	if m.AccountBalance == nil || m.IsFrozen || m.AccountBalance.LoanPrincipal <= 0 {
		return nil
	}

	data := m.UserID.String() + "-interest-turn-" + strconv.Itoa(m.CurrentTurn)
	idempKey := uuid.NewSHA1(ns, []byte(data))

	duplicate, err := s.checkIdempotency(ctx, tx, &idempKey)
	if err != nil {
		return err
	}
	if duplicate {
		return nil
	}

	interest := int64(float64(m.AccountBalance.LoanPrincipal) * 0.10)
	if interest <= 0 {
		return nil
	}

	m.AccountBalance.LoanPrincipal += interest
	if _, err := s.accountBalanceRepository.UpdateAccountBalanceTx(ctx, tx, m.AccountBalance); err != nil {
		return err
	}

	t := &entity.Transaction{
		UserID:         m.UserID,
		Type:           "INTEREST",
		Amount:         0,
		BalanceAfter:   m.AccountBalance.Balance,
		Description:    "利息加算",
		IsPrinted:      false,
		IdempotencyKey: &idempKey,
	}
	_, err = s.transactionRepository.CreateTransactionTx(ctx, tx, t)
	return err
}

func (s *accountService) ReconcileAccountsBatch(ctx context.Context) ([]uuid.UUID, *domain.BankAccountError) {
	var inconsistentUserIDs []uuid.UUID
	limit := 100
	offset := 0

	for {
		masters, err := s.accountRepository.GetMastersPage(ctx, limit, offset)
		if err != nil {
			return nil, domain.NewBankAccountError(domain.ErrorTypeInconsistent, err.Error())
		}
		if len(masters) == 0 {
			break
		}

		berr := s.withTx(ctx, func(tx *gorm.DB) error {
			for i := range masters {
				inconsistent, err := s.reconcileAccount(ctx, tx, &masters[i])
				if err != nil {
					return err
				}
				if inconsistent {
					inconsistentUserIDs = append(inconsistentUserIDs, masters[i].UserID)
				}
			}
			return nil
		})
		if berr != nil {
			return nil, berr
		}

		if len(masters) < limit {
			break
		}
		offset += limit
	}

	return inconsistentUserIDs, nil
}

func (s *accountService) reconcileAccount(ctx context.Context, tx *gorm.DB, m *entity.AccountMaster) (bool, error) {
	if m.AccountBalance == nil {
		return false, nil
	}

	sum, err := s.transactionRepository.GetTransactionSumByUserID(ctx, m.UserID)
	if err != nil {
		return false, err
	}

	if sum == m.AccountBalance.Balance {
		return false, nil
	}

	m.IsFrozen = true
	if _, err := s.accountRepository.UpdateMasterTx(ctx, tx, m); err != nil {
		return false, err
	}
	return true, nil
}

func (s *accountService) AdvanceTurnBatch(ctx context.Context) *domain.BankAccountError {
	if err := s.db.WithContext(ctx).Exec("UPDATE accounts_master SET current_turn = current_turn + 1 WHERE is_frozen = false").Error; err != nil {
		return domain.NewBankAccountError(domain.ErrorTypeInconsistent, err.Error())
	}
	return nil
}

// RestartAccount は口座を新しい冒険のために作り直す（ローン100万円・指定スコア・凍結解除）。
// 呼び出し側（account サービス）が、精算済みまたはゲームオーバーであることを確認する。
// 台帳は不変なので、残高は RESTART 取引で 0 に戻し、そのあと初期ローンを付与する。
// 残高は台帳の合計と一致する状態になるため、整合性チェックで凍結された口座も復旧できる。
func (s *accountService) RestartAccount(ctx context.Context, subjectID string, initialScore int) (domain.Account, *domain.BankAccountError) {
	if initialScore < 1 || initialScore > 10 {
		return domain.Account{}, domain.NewBankAccountError(domain.ErrorTypeInconsistent, "initial_score must be between 1 and 10")
	}

	const restartLoan = int64(1000000)
	var master *entity.AccountMaster
	err := s.withTx(ctx, func(tx *gorm.DB) error {
		var err error
		master, err = s.getMasterForUpdate(ctx, tx, subjectID)
		if err != nil {
			return err
		}
		ledgerSum, err := s.transactionRepository.GetTransactionSumByUserID(ctx, master.UserID)
		if err != nil {
			return err
		}
		if ledgerSum != 0 {
			reset := &entity.Transaction{
				UserID:       master.UserID,
				Type:         "RESTART",
				Amount:       -ledgerSum,
				BalanceAfter: 0,
				Description:  "冒険のやり直し",
			}
			if _, err := s.transactionRepository.CreateTransactionTx(ctx, tx, reset); err != nil {
				return err
			}
		}

		loan := &entity.Transaction{
			UserID:       master.UserID,
			Type:         "LOAN",
			Amount:       restartLoan,
			BalanceAfter: restartLoan,
			Description:  "初期ローン",
		}
		if _, err := s.transactionRepository.CreateTransactionTx(ctx, tx, loan); err != nil {
			return err
		}

		master.AccountBalance.Balance = restartLoan
		master.AccountBalance.LoanPrincipal = restartLoan
		if _, err := s.accountBalanceRepository.UpdateAccountBalanceTx(ctx, tx, master.AccountBalance); err != nil {
			return err
		}

		master.CreditScore = initialScore
		master.IsFrozen = false
		master.CurrentTurn = 0
		_, err = s.accountRepository.UpdateMasterTx(ctx, tx, master)
		return err
	})
	if err != nil {
		return domain.Account{}, err
	}
	return toDomainAccount(master), nil
}
