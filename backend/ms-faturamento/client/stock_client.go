package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type StockClient struct {
	baseURL string
	http    *http.Client
}

func NewStockClient(baseURL string) *StockClient {
	return &StockClient{
		baseURL: baseURL,
		http: &http.Client{
			Timeout: 3 * time.Second,
		},
	}
}

func (c *StockClient) DecreaseBalance(ctx context.Context, productCode string, qty int) error {
	body, _ := json.Marshal(map[string]int{"quantity": qty})

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPatch,
		fmt.Sprintf("%s/products/%s/decrease", c.baseURL, productCode),
		bytes.NewBuffer(body),
	)
	if err != nil{
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil{
		return fmt.Errorf("falaha ao chamar ms-estoque: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("ms-estoque retornou status %d", resp.StatusCode)
	}
	return nil
}