package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yta-ux/gerenciamento-loja/model"
)

type orderRepository struct {
	db *pgxpool.Pool
}

func NewOrderRepository(db *pgxpool.Pool) model.OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(ctx context.Context, order *model.Order) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	
	defer tx.Rollback(ctx)

	orderQuery := `
		INSERT INTO orders (id, client_id, status, total) 
		VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3, $4)
		RETURNING id
	`
	var orderID string
	err = tx.QueryRow(ctx, orderQuery, order.ID, order.ClientID, order.Status, order.Total).Scan(&orderID)
	if err != nil {
		return fmt.Errorf("failed to insert order: %w", err)
	}
	order.ID = orderID

	for i := range order.Items {
		item := &order.Items[i]

		var dbStock int
		productQuery := `SELECT stock FROM products WHERE id = $1 FOR UPDATE`
		err = tx.QueryRow(ctx, productQuery, item.ProductID).Scan(&dbStock)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return model.ErrProductNotFound
			}
			return fmt.Errorf("failed to lock product stock: %w", err)
		}

		if dbStock < item.Quantity {
			return model.ErrInsufficientStock
		}

		updateStockQuery := `UPDATE products SET stock = stock - $1 WHERE id = $2`
		_, err = tx.Exec(ctx, updateStockQuery, item.Quantity, item.ProductID)
		if err != nil {
			return fmt.Errorf("failed to update product stock: %w", err)
		}

		itemQuery := `
			INSERT INTO item_orders (order_id, product_id, quantity, price) 
			VALUES ($1, $2, $3, $4)
			RETURNING id
		`
		var itemID string
		err = tx.QueryRow(ctx, itemQuery, orderID, item.ProductID, item.Quantity, item.Price).Scan(&itemID)
		if err != nil {
			return fmt.Errorf("failed to insert order item: %w", err)
		}
		item.ID = itemID
		item.OrderID = orderID
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}


func (r *orderRepository) FindByID(ctx context.Context, id string) (model.Order, error) {
	orderQuery := `SELECT id, client_id, status, total, created_at FROM orders WHERE id = $1`
	itemsQuery := `
	SELECT io.id, 
	io.order_id, 
	io.product_id, 
	p.name AS product_name, 
	io.quantity, 
	io.price 
	FROM item_orders io
	JOIN products p ON io.product_id = p.id
	WHERE io.order_id = $1
	`

	
	var order model.Order
	err := r.db.QueryRow(ctx, orderQuery, id).Scan(
		&order.ID,
		&order.ClientID,
		&order.Status,
		&order.Total,
		&order.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Order{}, model.ErrOrderNotFound
		}
		return model.Order{}, fmt.Errorf("failed to query order: %w", err)
	}

	rows, err := r.db.Query(ctx, itemsQuery, order.ID)
	if err != nil {
		return model.Order{}, fmt.Errorf("failed to query order items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item model.ItemOrder
		err := rows.Scan(
			&item.ID,
			&item.OrderID,
			&item.ProductID,
			&item.ProductName,
			&item.Quantity,
			&item.Price,
		)
		if err != nil {
			return model.Order{}, fmt.Errorf("failed to scan order item: %w", err)
		}
		order.Items = append(order.Items, item)
	}

	if err = rows.Err(); err != nil {
		return model.Order{}, fmt.Errorf("error during items iteration: %w", err)
	}

	return order, nil
}

func (r *orderRepository) UpdateStatus(ctx context.Context, id string, status model.OrderStatus) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var currentStatus model.OrderStatus
	err = tx.QueryRow(ctx, "SELECT status FROM orders WHERE id = $1 FOR UPDATE", id).Scan(&currentStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ErrOrderNotFound
		}
		return fmt.Errorf("failed to query order status: %w", err)
	}

	if currentStatus != model.StatusPending {
		return model.ErrInvalidStatusTransition
	}

	if status == model.StatusCanceled {
		rows, err := tx.Query(ctx, "SELECT product_id, quantity FROM item_orders WHERE order_id = $1", id)
		if err != nil {
			return fmt.Errorf("failed to query order items for refund: %w", err)
		}
		defer rows.Close()

		type refundItem struct {
			productID string
			quantity  int
		}
		var items []refundItem
		for rows.Next() {
			var ri refundItem
			if err := rows.Scan(&ri.productID, &ri.quantity); err != nil {
				return fmt.Errorf("failed to scan item for refund: %w", err)
			}
			items = append(items, ri)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("error reading order items for refund: %w", err)
		}

		for _, item := range items {
			_, err = tx.Exec(ctx, "UPDATE products SET stock = stock + $1 WHERE id = $2", item.quantity, item.productID)
			if err != nil {
				return fmt.Errorf("failed to refund stock for product %s: %w", item.productID, err)
			}
		}
	}

	_, err = tx.Exec(ctx, "UPDATE orders SET status = $1 WHERE id = $2", status, id)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *orderRepository) ListOrders(ctx context.Context, limit int, offset int) ([]model.Order, error) {
	query := `SELECT id, client_id, status, total, created_at FROM orders LIMIT $1 OFFSET $2`
	queryItems := `
	SELECT io.id, 
	io.order_id, 
	io.product_id, 
	p.name AS product_name, 
	io.quantity, 
	io.price 
	FROM item_orders io
	JOIN products p ON io.product_id = p.id
	WHERE io.order_id = ANY($1)
	`

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list orders: %w", err)
	}
	defer rows.Close()

	var orders []model.Order
	var orderIDs []string
	orderMap := make(map[string]int)

	for rows.Next() {
		var o model.Order
		err := rows.Scan(
			&o.ID,
			&o.ClientID,
			&o.Status,
			&o.Total,
			&o.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}

		o.Items = []model.ItemOrder{}
		orders = append(orders, o)

		orderIDs = append(orderIDs, o.ID)
		orderMap[o.ID] = len(orders) - 1
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error during orders iteration: %w", err)
	}

	if len(orderIDs) > 0 {
		rowsItem, errItems := r.db.Query(ctx, queryItems, orderIDs)
		if errItems != nil {
			return nil, fmt.Errorf("failed to query order items: %w", errItems)
		}
		defer rowsItem.Close()
		for rowsItem.Next() {
			var item model.ItemOrder
			err := rowsItem.Scan(
				&item.ID,
				&item.OrderID,
				&item.ProductID,
				&item.ProductName,
				&item.Quantity,
				&item.Price,
			)
			if err != nil {
				return nil, fmt.Errorf("failed to scan items order: %w", err)
			}
			if idx, ok := orderMap[item.OrderID]; ok {
				orders[idx].Items = append(orders[idx].Items, item)
			}
		}
		if err = rowsItem.Err(); err != nil {
			return nil, fmt.Errorf("error during items iteration: %w", err)
		}
	}

	return orders, nil
}
