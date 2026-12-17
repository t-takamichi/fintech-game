package client

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// StockClient は stock サービスの内部 API を呼ぶ
type StockClient interface {
	ResetHoldings(ctx context.Context, subjectID string) error
}

type httpStockClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewHTTPStockClient(baseURL string) StockClient {
	return &httpStockClient{baseURL: baseURL, httpClient: &http.Client{Timeout: 10 * time.Second}}
}

func (c *httpStockClient) ResetHoldings(ctx context.Context, subjectID string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/stock/holdings/reset/"+subjectID, bytes.NewReader(nil))
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("stock API error (%d): %s", resp.StatusCode, string(body))
	}
	return nil
}
