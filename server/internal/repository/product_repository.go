package repository

import (
	"context"
	"database/sql"
	"time"

	openapi "github.com/GIT_USER_ID/GIT_REPO_ID/go"
	"github.com/google/uuid"
)

type ProductRepo struct {
	db *sql.DB
}

func NewProductRepo(db *sql.DB) *ProductRepo {
	return &ProductRepo{db: db}
}

func (r *ProductRepo) CreateProduct(ctx context.Context, p *openapi.ProductCreate) (*openapi.ProductResponse, error) {
	id := uuid.New()
	_, err := r.db.ExecContext(ctx, 
		`INSERT INTO products
		(id, name, description, price, stock, category, status, seller_id, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		id, p.Name, p.Description, p.Price, p.Stock, p.Category, p.SellerId, time.Now(), time.Now(),
	)

	if err != nil {
		return nil, err
	}

	return &openapi.ProductResponse{
		Id: id.String(),
	}, nil
}

func (r *ProductRepo) GetProductByID(ctx context.Context, id uuid.UUID) (*openapi.ProductResponse, error) {
	row := r.db.QueryRowContext(ctx, 
		`SELECT id, name, description, price, stock, category, status, seller_id, created_at, updated_at
		FROM products WHERE id=$1`,
		id,
	)

	var p openapi.ProductResponse
	err := row.Scan(
		&p.Id, &p.Name, &p.Description, &p.Price, &p.Stock, 
		&p.Category, &p.SellerId, &p.CreatedAt, &p.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (r *ProductRepo) GetProduсts(limit, offset int) ([]*openapi.ProductResponse, error) {
	query := `
	SELECT id, name, description, price, stock, category, status, seller_id, created_at, updated_at
	FROM products
	ORDER BY created_at DESC
	LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*openapi.ProductResponse
	for rows.Next() {
		var p openapi.ProductResponse
		if err := rows.Scan(
			&p.Id, &p.Name, &p.Description, &p.Price,
			&p.Stock, &p.Category, &p.Status,
			&p.SellerId, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		products = append(products, &p)
	}

	return products, rows.Err()
}

func (r *ProductRepo) Update(ctx context.Context, p *openapi.ProductUpdate) error {
	query := `
		UPDATE products
		SET name = $1,
		    description = $2,
		    price = $3,
		    stock = $4,
		    category = $5,
		    status = $6,
		    updated_at = now()
		WHERE id = $7
	`

	result, err := r.db.ExecContext(ctx, query,
		p.Name, p.Description, p.Price, 
		p.Stock, p.Category, p.Status,
	)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *ProductRepo) AdjustStock(ctx context.Context, productID string, delta int) error {
    _, err := r.db.ExecContext(ctx,
        `UPDATE products SET stock = stock + $1 WHERE id = $2`, delta, productID)
    return err
}

func (r *ProductRepo) IncrementPromoUsage(ctx context.Context, promoID string) error {
    _, err := r.db.ExecContext(ctx,
        `UPDATE promo_codes SET current_uses = current_uses + 1 WHERE id = $1`, promoID)
    return err
}

func (r *ProductRepo) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.ExecContext(ctx, 
		`DELETE FROM products WHERE id = $1`,
		id,
	)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}