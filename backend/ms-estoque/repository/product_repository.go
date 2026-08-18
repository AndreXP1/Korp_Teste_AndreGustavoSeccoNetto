package repository

import (
	"context"
	"errors"
	"ms-estoque/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository{
	return &ProductRepository{db: db}
}

func (r *ProductRepository) List(ctx context.Context) ([]model.Product, error) {
	rows, err := r.db.Query(ctx, `
	SELECT id, code, description, balance, created_at, updated_at
	FROM products
	ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next(){
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Code, &p.Description, &p.Balance, &p.CreatedAt, &p.UpdatedAt);
		err != nil{
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

func (r *ProductRepository) Create(ctx context.Context, p model.Product) (model.Product, error){
	err := r.db.QueryRow(ctx, `
	INSERT INTO products (code, description, balance)
	VALUES ($1, $2, $3)
	RETURNING id, code, description, balance, created_at, updated_at
	`, p.Code, p.Description, p.Balance).Scan(&p.ID, &p.Code, &p.Description, &p.Balance, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

func (r *ProductRepository) DecreaseBalanceByCode(ctx context.Context, code string, qty int) error{
	cmd, err := r.db.Exec(ctx, `
			UPDATE products
			SET balance = balance - $1,
				updated_at = NOW()
			WHERE code = $2
			AND balance >= $1
	`, qty, code)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("saldo insuficiente ou produto não encontrado")
	}
	return nil
}