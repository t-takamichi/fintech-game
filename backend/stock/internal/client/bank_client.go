package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type BankAccountResponse struct {
	Balance       int64 `json:"Balance"`
	LoanPrincipal int64 `json:"LoanPrincipal"`
	NetAsset      int64 `json:"NetAsset"`
	IsDebt        bool  `json:"IsDebt"`
	IsFrozen      bool  `json:"IsFrozen"`
	CurrentTurn   int   `json:"CurrentTurn"`
	CreditScore   int   `json:"CreditScore"`
}

type BankAccountStatus struct {
	Balance       int64 `json:"balance"`
	LoanPrincipal int64 `json:"loan_principal"`
	NetAsset      int64 `json:"net_asset"`
	IsDebt        bool  `json:"is_debt"`
	IsFrozen      bool  `json:"is_frozen"`
	CurrentTurn   int   `json:"current_turn"`
	CreditScore   int   `json:"credit_score"`
}

type BankClient interface {
	GetAccountStatus(ctx context.Context, subjectID string) (*BankAccountStatus, error)
	ExecuteTransaction(ctx context.Context, subjectID string, amount int64, txType, description, idempotencyKey string) (*BankAccountResponse, error)
	SettleAccount(ctx context.Context, subjectID string) (*BankAccountResponse, error)
}

type httpBankClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewHTTPBankClient(baseURL string) BankClient {
	return &httpBankClient{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *httpBankClient) GetAccountStatus(ctx context.Context, subjectID string) (*BankAccountStatus, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/bank/account/"+subjectID+"/status", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("bank status error (%d): %s", resp.StatusCode, string(body))
	}

	var status BankAccountStatus
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return nil, err
	}
	return &status, nil
}

func (c *httpBankClient) ExecuteTransaction(ctx context.Context, subjectID string, amount int64, txType, description, idempotencyKey string) (*BankAccountResponse, error) {
	payload := map[string]interface{}{
		"subject_id":      subjectID,
		"amount":          amount,
		"type":            txType,
		"description":     description,
		"idempotency_key": idempotencyKey,
	}
	return c.postForAccount(ctx, "/internal/bank-accounts/transaction/execute", payload)
}

func (c *httpBankClient) SettleAccount(ctx context.Context, subjectID string) (*BankAccountResponse, error) {
	payload := map[string]interface{}{
		"subject_id": subjectID,
	}
	return c.postForAccount(ctx, "/internal/bank-accounts/settle", payload)
}

func (c *httpBankClient) postForAccount(ctx context.Context, path string, payload interface{}) (*BankAccountResponse, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("bank API error (%d): %s", resp.StatusCode, string(body))
	}

	var acc BankAccountResponse
	if err := json.NewDecoder(resp.Body).Decode(&acc); err != nil {
		return nil, err
	}
	return &acc, nil
}
