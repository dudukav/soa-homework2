package repository

import (
	"context"
	"database/sql"
	"time"

	openapi "github.com/GIT_USER_ID/GIT_REPO_ID/go"
	"github.com/google/uuid"
)

type OrderRepo struct {
	db *sql.DB
}

func NewOrderRepo(db *sql.DB) *OrderRepo {
	return &OrderRepo{db: db}
}

func (r *OrderRepo) HasActiveOrder(ctx context.Context, userID string) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(1)
		FROM orders
		WHERE user_id = $1 AND status IN ('CREATED', 'PAYMENT_PENDING')
	`, userID).Scan(&count)
	return count > 0, err
}

func (r *OrderRepo) CreateOrder(
	ctx context.Context,
	p *openapi.OrderCreate,
	items []openapi.OrderItem,
) (*openapi.OrderResponse, error) {

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	orderID := uuid.New()

	var total float64
	for _, item := range items {
		total += float64(item.Quantity) * item.PriceAtOrder
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO orders (id, user_id, total_amount, status, created_at)
		VALUES ($1, $2, $3, $4, now())
	`,
		orderID,
		p.UserId,
		total,
		"CREATED",
	)
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		itemID := uuid.New()

		_, err = tx.ExecContext(ctx, `
			INSERT INTO order_items (id, order_id, product_id, quantity, price_at_order)
			VALUES ($1, $2, $3, $4, $5)
		`,
			itemID,
			orderID,
			item.ProductId,
			item.Quantity,
			item.PriceAtOrder,
		)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	resp := &openapi.OrderResponse{
		Id:          orderID.String(),
		UserId:      p.UserId,
		TotalAmount: total,
		Status:      "CREATED",
		Items:       items,
	}

	return resp, nil
}

func (r *OrderRepo) GetLastUserOperation(ctx context.Context, userID string, opType string) (*time.Time, error) {
	var ts time.Time
	err := r.db.QueryRowContext(ctx, `
		SELECT created_at
		FROM user_operations
		WHERE user_id = $1 AND operation_type = $2
		ORDER BY created_at DESC
		LIMIT 1
	`, userID, opType).Scan(&ts)
	if err == sql.ErrNoRows {
		return &time.Time{}, nil
	}
	return nil, err
}

func (r *OrderRepo) GetOrderByID(ctx context.Context, orderID uuid.UUID) (*openapi.OrderResponse, error) {
	var order openapi.OrderResponse

	row := r.db.QueryRowContext(ctx, `
		SELECT id, status, promo_code, created_at, updated_at
		FROM orders
		WHERE id = $1`, orderID,
	)
	err := row.Scan(&order.Id, &order.Status, &order.PromoCode, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT product_id, quantity, price_at_order
		FROM order_items
		WHERE order_id = $1`, orderID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []openapi.OrderItem
	var total float64
	for rows.Next() {
		var item openapi.OrderItem
		err := rows.Scan(&item.ProductId, &item.Quantity, &item.PriceAtOrder)
		if err != nil {
			return nil, err
		}
		total += float64(item.Quantity) * item.PriceAtOrder
		items = append(items, item)
	}
	order.Items = items
	order.TotalAmount = total
	order.DiscountAmount = 0

	return &order, nil
}

func (r *OrderRepo) UpdateOrder(ctx context.Context, orderID uuid.UUID, updatedItems []openapi.OrderItem) (*openapi.OrderResponse, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `DELETE FROM order_items WHERE order_id = $1`, orderID)
	if err != nil {
		return nil, err
	}

	var total float64
	for _, item := range updatedItems {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO order_items (id, order_id, product_id, quantity, price_at_order)
			VALUES ($1, $2, $3, $4, $5)`,
			uuid.New(), orderID, item.ProductId, item.Quantity, item.PriceAtOrder,
		)
		if err != nil {
			return nil, err
		}
		total += float64(item.Quantity) * item.PriceAtOrder
	}

	_, err = tx.ExecContext(ctx, `UPDATE orders SET updated_at = NOW() WHERE id = $1`, orderID)
	if err != nil {
		return nil, err
	}

	err = tx.Commit()
	if err != nil {
		return nil, err
	}

	return &openapi.OrderResponse{
		Id:             orderID.String(),
		Items:          updatedItems,
		TotalAmount:    total,
		DiscountAmount: 0,
		Status:         "CREATED",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}, nil
}

func (r *OrderRepo) CancelOrder(ctx context.Context, tx *sql.Tx, orderID uuid.UUID) error {
	_, err := tx.ExecContext(ctx, `UPDATE orders SET status='CANCELED', updated_at=NOW() WHERE id=$1`, orderID)
	return err
}

func (r *OrderRepo) InsertUserOperation(ctx context.Context, tx *sql.Tx, userID string, opType string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO user_operations (id, user_id, operation_type, created_at)
		VALUES ($1, $2, $3, NOW())
	`, uuid.New(), userID, opType)
	return err
}

func (r *OrderRepo) GetActiveOrderByUser(ctx context.Context, userID string) (*openapi.OrderResponse, error) {
	var orderID uuid.UUID
	row := r.db.QueryRowContext(ctx, `
		SELECT id
		FROM orders
		WHERE user_id = $1 AND status IN ('CREATED', 'PAYMENT_PENDING')
		ORDER BY created_at DESC
		LIMIT 1
	`, userID)

	err := row.Scan(&orderID)
	if err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		return nil, err
	}

	return r.GetOrderByID(ctx, orderID)
}

func (r *OrderRepo) DeleteOrder(ctx context.Context, orderID uuid.UUID) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `DELETE FROM order_items WHERE order_id = $1`, orderID)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `DELETE FROM orders WHERE id = $1`, orderID)
	if err != nil {
		return err
	}

	return tx.Commit()
}