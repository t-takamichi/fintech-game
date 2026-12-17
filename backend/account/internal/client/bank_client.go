package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github/t-takamichi/fintech-game/backend/account/internal/domain"
)

type BankClient interface {
	CreateAccount(ctx context.Context, subjectID string, initialScore int) error
	InitializeAccount(ctx context.Context, subjectID string, idempotencyKey string) error
	GetAccountStatus(ctx context.Context, subjectID string) (*domain.BankAccountStatus, error)
	RestartAccount(ctx context.Context, subjectID string, initialScore int) error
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

func (c *httpBankClient) CreateAccount(ctx context.Context, subjectID string, initialScore int) error {
	payload := map[string]interface{}{
		"subject_id":    subjectID,
		"initial_score": initialScore,
	}
	return c.postJSON(ctx, "/internal/bank-accounts/create", payload)
}

func (c *httpBankClient) InitializeAccount(ctx context.Context, subjectID string, idempotencyKey string) error {
	payload := map[string]interface{}{
		"subject_id":      subjectID,
		"idempotency_key": idempotencyKey,
	}
	return c.postJSON(ctx, "/internal/bank-accounts/initialize", payload)
}

func (c *httpBankClient) RestartAccount(ctx context.Context, subjectID string, initialScore int) error {
	payload := map[string]interface{}{
		"subject_id":    subjectID,
		"initial_score": initialScore,
	}
	return c.postJSON(ctx, "/internal/bank-accounts/restart", payload)
}

func (c *httpBankClient) GetAccountStatus(ctx context.Context, subjectID string) (*domain.BankAccountStatus, error) {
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

	var status domain.BankAccountStatus
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return nil, err
	}
	return &status, nil
}

func (c *httpBankClient) postJSON(ctx context.Context, path string, payload interface{}) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("bank API error (%d): %s", resp.StatusCode, string(body))
	}
	return nil
}
