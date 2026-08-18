package handler

import "time"

type InvoiceItem struct {
	ID          int64     `json:"id"`
	InvoiceID   int64     `json:"invoice_id"`
	ProductCode string    `json:"product_code"`
	Quantity    int       `json:"quantity"`
	CreatedAt   time.Time `json:"created_at"`
}

type Invoice struct {
	ID        int64         `json:"id"`
	Number    int64         `json:"number"`
	Status    string        `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
	ClosedAt  *time.Time    `json:"closed_at,omitempty"`
	Items     []InvoiceItem `json:"items"`
}

