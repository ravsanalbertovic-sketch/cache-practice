package adapters

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"ravsanalbertovic-sketch/cache-practice/practice-1/internal/basic"
	"ravsanalbertovic-sketch/cache-practice/practice-1/internal/entity"
)

type dbImplement struct {
	client *pgxpool.Pool
}

func NewDBImplement(client *pgxpool.Pool) DB {
	return &dbImplement{client: client}
}

func (d dbImplement) Save(ctx context.Context, product entity.Product) error {
	query := `INSERT INTO products (id, title) VALUES ($1, $2)`
	_, err := d.client.Exec(ctx, query, product.ID(), product.Title())
	if err != nil {
		var pgError *pgconn.PgError
		if ok := errors.As(err, &pgError); ok && pgError.Code == "23505" {
			return basic.ErrAlreadyExists
		}
		return fmt.Errorf("failed to save product: %w", err)
	}
	return nil
}

func (d dbImplement) Get(ctx context.Context, id string) (entity.Product, error) {
	query := `SELECT id, title FROM products WHERE id = $1`
	var prodID, title string

	err := d.client.QueryRow(ctx, query, id).Scan(&prodID, &title)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Product{}, fmt.Errorf("product not found: %w", err)
		}
		return entity.Product{}, fmt.Errorf("failed to get product: %w", err)
	}

	return *entity.NewProduct(prodID, title), nil
}

func (d dbImplement) GetAll(ctx context.Context) ([]entity.Product, error) {
	query := `SELECT id, title FROM products`
	rows, err := d.client.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query products: %w", err)
	}
	defer rows.Close()

	var products []entity.Product
	for rows.Next() {
		var prodID, title string
		if err := rows.Scan(&prodID, &title); err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}
		products = append(products, *entity.NewProduct(prodID, title))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return products, nil
}

func (d dbImplement) Update(ctx context.Context, product entity.Product) error {
	query := `UPDATE products SET title = $1 WHERE id = $2`
	cmdTag, err := d.client.Exec(ctx, query, product.Title(), product.ID())
	if err != nil {
		var pgError *pgconn.PgError
		if ok := errors.As(err, &pgError); ok && pgError.Code == "23505" {
			return basic.ErrAlreadyExists
		}
		return fmt.Errorf("failed to update product: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("product with id %s not found", product.ID())
	}
	return nil
}

func (d dbImplement) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM products WHERE id = $1`
	cmdTag, err := d.client.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("product with id %s not found", id)
	}
	return nil
}
