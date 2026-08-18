package repository


import (
	"context"
	"errors"

	"ms-faturamento/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type InvoiceRepository struct {
	db *pgxpool.Pool
}

func NewInvoiceRepository(db *pgxpool.Pool) *InvoiceRepository {
	return &InvoiceRepository{db: db}
}

func (r *InvoiceRepository) Create(ctx context.Context, items []model.InvoiceItem)(model.Invoice, error){
	if len(items) == 0{
		return model.Invoice{}, errors.New("a nota deve ter ao menos 1 item")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return model.Invoice{}, err
	}
	defer tx.Rollback(ctx)

	var inv model.Invoice
	err = tx.QueryRow(ctx, `
			INSERT INTO invoices DEFAULT VALUES
			RETURNING id, number, status, created_at, updated_at, closed_at
	`).Scan(&inv.ID, &inv.Number, &inv.Status, &inv.CreatedAt, &inv.UpdatedAt, &inv.ClosedAt)
	if err != nil {
		return model.Invoice{}, err
	}

	for _, it := range items{
		var created model.InvoiceItem
		err = tx.QueryRow(ctx, `
				INSERT INTO invoice_items (invoice_id, product_code, quantity)
				VALUES ($1, $2, $3)
				RETURNING id, invoice_id, product_code, quantity, created_at
		`, inv.ID, it.ProductCode, it.Quantity).Scan(&created.ID, &created.InvoiceID, &created.ProductCode, &created.Quantity, &created.CreatedAt)
		if err != nil {
			return model.Invoice{}, err
		}
		inv.Items = append(inv.Items, created)
	}
	if err := tx.Commit(ctx); err != nil{
		return model.Invoice{}, err
	}
	return inv, nil
}


func (r *InvoiceRepository) GetByID(ctx context.Context, id int64)(model.Invoice, error){
	var inv model.Invoice
	err := r.db.QueryRow(ctx, `
			SELECT id, number, status, created_at, updated_at, closed_at
			FROM invoices
			WHERE id = $1
	`, id).Scan(&inv.ID, &inv.Number, &inv.Status, &inv.CreatedAt, &inv.UpdatedAt, &inv.ClosedAt)
	if err != nil{
		return model.Invoice{}, err
	}

	rows, err := r.db.Query(ctx, `
			SELECT id, invoice_id, product_code, quantity, created_at
			FROM invoice_items
			WHERE invoice_id = $1
			ORDER BY id
	`, id)
	if err != nil {
		return model.Invoice{}, err
	}
	defer rows.Close()

	for rows.Next(){
		var it model.InvoiceItem
		if err := rows.Scan(&it.ID, &it.InvoiceID, &it.ProductCode, &it.Quantity, &it.CreatedAt); 
		err != nil{
			return model.Invoice{}, err
		}
		inv.Items = append(inv.Items, it)
	}
	return inv, rows.Err()
}

func (r *InvoiceRepository) CloseIfOpen(ctx context.Context, id int64) error{
	cmd, err := r.db.Exec(ctx, `
		UPDATE invoices
		SET status = 'CLOSED',
			closed_at = NOW(),
			updated_at = NOW()
		WHERE id = $1 AND status = 'OPEN'
	`, id)
	if err != nil {
		return err
	}

	if cmd.RowsAffected() == 0{
		return errors.New("nota não encontrada ou já fechada")
	}
	return nil
}

func (r *InvoiceRepository) List(ctx context.Context) ([]model.Invoice, error) {
        rows, err := r.db.Query(ctx, `
                SELECT id, number, status, created_at, updated_at, closed_at
                FROM invoices
                ORDER BY id DESC
        `)
        if err != nil {
                return nil, err
        }
        defer rows.Close()

        var invoices []model.Invoice
        for rows.Next() {
                var inv model.Invoice
                if err := rows.Scan(&inv.ID, &inv.Number, &inv.Status, &inv.CreatedAt, &inv.UpdatedAt, &inv.ClosedAt); err != nil {
                        return nil, err
                }

                itemRows, err := r.db.Query(ctx, `
                        SELECT id, invoice_id, product_code, quantity, created_at
                        FROM invoice_items
                        WHERE invoice_id = $1
                        ORDER BY id
                `, inv.ID)
                if err != nil {
                        return nil, err
                }

                for itemRows.Next() {
                        var it model.InvoiceItem
                        if err := itemRows.Scan(&it.ID, &it.InvoiceID, &it.ProductCode, &it.Quantity, &it.CreatedAt); err != nil {
                                itemRows.Close()
                                return nil, err
                        }
                        inv.Items = append(inv.Items, it)
                }
                if err := itemRows.Err(); err != nil {
                        itemRows.Close()
                        return nil, err
                }
                itemRows.Close()

                invoices = append(invoices, inv)
        }

        return invoices, rows.Err()
}