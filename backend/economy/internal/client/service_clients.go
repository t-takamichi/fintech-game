package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github/t-takamichi/fintech-game/backend/economy/internal/domain"
)

type StockClient interface {
	ListStocks(ctx context.Context) ([]domain.StockSnapshot, error)
	ConsumePendingOrders(ctx context.Context) ([]domain.PendingOrderSummary, error)
	UpdatePrices(ctx context.Context, items []domain.PriceUpdateItem) error
	LiquidateAll(ctx context.Context) error
}

type BankClient interface {
	ApplyInterestBatch(ctx context.Context) error
	AdvanceTurnBatch(ctx context.Context) error
}

type AccountClient interface {
	SyncAllActiveCycles(ctx context.Context) error
}

type httpClientBase struct {
	baseURL string
	client  *http.Client
}

func (c *httpClientBase) doJSON(ctx context.Context, method, path string, reqBody, respBody interface{}) error {
	var bodyReader io.Reader
	if reqBody != nil {
		b, err := json.Marshal(reqBody)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return err
	}
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error %s (%d): %s", path, resp.StatusCode, string(raw))
	}

	if respBody != nil {
		if err := json.NewDecoder(resp.Body).Decode(respBody); err != nil {
			return err
		}
	}
	return nil
}

type httpStockClient struct {
	httpClientBase
}

func NewHTTPStockClient(baseURL string) StockClient {
	return &httpStockClient{httpClientBase{baseURL: baseURL, client: &http.Client{Timeout: 15 * time.Second}}}
}

func (c *httpStockClient) ListStocks(ctx context.Context) ([]domain.StockSnapshot, error) {
	var stocks []domain.StockSnapshot
	err := c.doJSON(ctx, http.MethodGet, "/api/stock/stocks", nil, &stocks)
	return stocks, err
}

func (c *httpStockClient) ConsumePendingOrders(ctx context.Context) ([]domain.PendingOrderSummary, error) {
	var summaries []domain.PendingOrderSummary
	err := c.doJSON(ctx, http.MethodPost, "/internal/stock/orders/consume-pending", nil, &summaries)
	return summaries, err
}

func (c *httpStockClient) UpdatePrices(ctx context.Context, items []domain.PriceUpdateItem) error {
	return c.doJSON(ctx, http.MethodPost, "/internal/stock/prices/update", items, nil)
}

func (c *httpStockClient) LiquidateAll(ctx context.Context) error {
	return c.doJSON(ctx, http.MethodPost, "/internal/stock/liquidate-all", nil, nil)
}

type httpBankClient struct {
	httpClientBase
}

func NewHTTPBankClient(baseURL string) BankClient {
	return &httpBankClient{httpClientBase{baseURL: baseURL, client: &http.Client{Timeout: 15 * time.Second}}}
}

func (c *httpBankClient) ApplyInterestBatch(ctx context.Context) error {
	return c.doJSON(ctx, http.MethodPost, "/internal/bank-accounts/batch/interest", nil, nil)
}

func (c *httpBankClient) AdvanceTurnBatch(ctx context.Context) error {
	return c.doJSON(ctx, http.MethodPost, "/internal/bank-accounts/batch/advance-turn", nil, nil)
}

type httpAccountClient struct {
	httpClientBase
}

func NewHTTPAccountClient(baseURL string) AccountClient {
	return &httpAccountClient{httpClientBase{baseURL: baseURL, client: &http.Client{Timeout: 15 * time.Second}}}
}

func (c *httpAccountClient) SyncAllActiveCycles(ctx context.Context) error {
	return c.doJSON(ctx, http.MethodPost, "/internal/account/batch/advance-cycle", nil, nil)
}
