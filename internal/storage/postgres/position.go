package postgres

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/Izumra/order-service-BC/domain/entity"
	"github.com/Izumra/order-service-BC/internal/storage"
	"github.com/google/uuid"
)

func (s *Storage) PosesByOrderId(ctx context.Context, idOrder uuid.UUID) ([]entity.Position, error) {
	db, err := s.checkConnection(ctx)
	if err != nil {
		return nil, err
	}

	query := `
        SELECT 
            id, id_order, title, costs, valute,
            id_product, link, preview_link
        FROM positions 
        WHERE id_order = $1
        ORDER BY id
    `

	rows, err := db.Query(ctx, query, idOrder)
	if err != nil {
		return nil, fmt.Errorf("failed to get positions by order id: %w", err)
	}
	defer rows.Close()

	var positions []entity.Position

	for rows.Next() {
		var pos entity.Position

		err := rows.Scan(
			&pos.Id,
			&pos.IdOrder,
			&pos.Title,
			&pos.Costs,
			&pos.Valute,
			&pos.IdProduct,
			&pos.Link,
			&pos.PreviewLink,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan position: %w", err)
		}

		positions = append(positions, pos)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return positions, nil
}

func (s *Storage) AddPosToOrder(ctx context.Context, idOrder uuid.UUID, pos entity.Position) error {
	db, err := s.checkConnection(ctx)
	if err != nil {
		return err
	}

	checkOrderQuery := `SELECT COUNT(*) FROM orders WHERE id = $1`
	var orderCount int
	err = db.QueryRow(ctx, checkOrderQuery, idOrder).Scan(&orderCount)
	if err != nil {
		return fmt.Errorf("failed to check order existence: %w", err)
	}

	if orderCount == 0 {
		return storage.ErrOrderNotFound
	}

	if pos.Id == uuid.Nil {
		pos.Id = uuid.New()
	}

	pos.IdOrder = idOrder

	query := `
        INSERT INTO positions (
            id, id_order, title, costs, valute,
            id_product, link, preview_link
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
    `

	_, err = db.Exec(
		ctx,
		query,
		pos.Id,
		pos.IdOrder,
		pos.Title,
		pos.Costs,
		pos.Valute,
		pos.IdProduct,
		pos.Link,
		pos.PreviewLink,
	)
	if err != nil {
		if strings.Contains(err.Error(), "foreign key constraint") {
			return storage.ErrOrderNotFound
		}

		if strings.Contains(err.Error(), "duplicate key") {
			return fmt.Errorf("position with id %s already exists", pos.Id)
		}

		return fmt.Errorf("failed to add position to order: %w", err)
	}

	updateOrderSumQuery := `
        UPDATE orders 
        SET sum = (
            SELECT COALESCE(SUM(costs), 0) 
            FROM positions 
            WHERE id_order = $1
        )
        WHERE id = $1
    `

	_, err = db.Exec(ctx, updateOrderSumQuery, idOrder)
	if err != nil {
		log.Printf("warning: failed to update order sum: %v", err)
	}

	return nil
}
