package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Izumra/order-service-BC/domain/dto"
	"github.com/Izumra/order-service-BC/domain/entity"
	"github.com/Izumra/order-service-BC/internal/storage"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *Storage) AddOrder(ctx context.Context, order *entity.Order) (uuid.UUID, error) {
	db, err := s.checkConnection(ctx)
	if err != nil {
		return uuid.Nil, err
	}

	if order.Id == uuid.Nil {
		order.Id = uuid.New()
	}

	query := `
        INSERT INTO orders (
            id, sum, status, date_of_order, valute, 
            id_panel, id_user, id_bill, id_panel_owner
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
        RETURNING id
    `

	err = db.QueryRow(
		ctx,
		query,
		order.Id,
		order.Sum,
		order.Status,
		order.DateOfOrder,
		order.Valute,
		order.IdPanel,
		order.IdUser,
		order.IdBill,
		order.IdPanelOwner,
	).Scan(&order.Id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to add order: %w", err)
	}

	return order.Id, nil
}

func (s *Storage) UpdateOrderStatus(ctx context.Context, data dto.OrderKeys, status string) error {
	db, err := s.checkConnection(ctx)
	if err != nil {
		return err
	}

	query := `
        UPDATE orders 
        SET status = $1 
        WHERE id = $2 AND id_panel = $3
    `

	result, err := db.Exec(
		ctx,
		query,
		status,
		data.Id,
		data.IdPanel,
	)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return storage.ErrOrderNotFound
	}

	return nil
}

func (s *Storage) RejectOrder(ctx context.Context, data dto.OrderKeys) error {
	db, err := s.checkConnection(ctx)
	if err != nil {
		return err
	}

	query := `
        UPDATE orders 
        SET status = 'rejected' 
        WHERE id = $1 AND id_panel = $2
    `

	result, err := db.Exec(
		ctx,
		query,
		data.Id,
		data.IdPanel,
	)
	if err != nil {
		return fmt.Errorf("failed to reject order: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return storage.ErrOrderNotFound
	}

	return nil
}

func (s *Storage) DeleteRejectedOrders(ctx context.Context, dateStart, dateEnd time.Time) error {
	db, err := s.checkConnection(ctx)
	if err != nil {
		return err
	}

	query := `
        DELETE FROM orders 
        WHERE status = 'rejected' 
        AND date_of_order BETWEEN $1 AND $2
    `

	_, err = db.Exec(
		ctx,
		query,
		dateStart,
		dateEnd,
	)
	if err != nil {
		return fmt.Errorf("failed to delete rejected orders: %w", err)
	}

	return nil
}

func (s *Storage) OrderById(ctx context.Context, id string, idPanel int64) (entity.Order, error) {
	db, err := s.checkConnection(ctx)
	if err != nil {
		return entity.Order{}, err
	}

	orderUUID, err := uuid.Parse(id)
	if err != nil {
		return entity.Order{}, fmt.Errorf("invalid order id: %w", err)
	}

	query := `
        SELECT 
            id, sum, status, date_of_order, valute,
            id_panel, id_user, id_bill, id_panel_owner
        FROM orders 
        WHERE id = $1 AND id_panel = $2
    `

	var order entity.Order

	err = db.QueryRow(
		ctx,
		query,
		orderUUID,
		idPanel,
	).Scan(
		&order.Id,
		&order.Sum,
		&order.Status,
		&order.DateOfOrder,
		&order.Valute,
		&order.IdPanel,
		&order.IdUser,
		&order.IdBill,
		&order.IdPanelOwner,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Order{}, storage.ErrOrderNotFound
		}
		return entity.Order{}, fmt.Errorf("failed to get order by id: %w", err)
	}

	return order, nil
}

func (s *Storage) CountOrdersByPanelId(
	ctx context.Context,
	idPanel int64,
	status string,
	dateStart, dateEnd time.Time,
) (int64, error) {
	db, err := s.checkConnection(ctx)
	if err != nil {
		return 0, err
	}

	var count int64
	var query string
	var args []any

	if status != "" {
		query = `
            SELECT COUNT(*) 
            FROM orders 
            WHERE id_panel = $1 
            AND status = $2 
            AND date_of_order BETWEEN $3 AND $4
        `
		args = []any{idPanel, status, dateStart, dateEnd}
	} else {
		query = `
            SELECT COUNT(*) 
            FROM orders 
            WHERE id_panel = $1 
            AND date_of_order BETWEEN $2 AND $3
        `
		args = []any{idPanel, dateStart, dateEnd}
	}

	err = db.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count orders: %w", err)
	}

	return count, nil
}

func (s *Storage) IncomeByPanelId(
	ctx context.Context,
	idPanel int64,
	dateStart, dateEnd time.Time,
) (float64, error) {
	db, err := s.checkConnection(ctx)
	if err != nil {
		return 0, err
	}

	query := `
        SELECT SUM(sum) 
        FROM orders 
        WHERE id_panel = $1 
        AND status = 'approved'
        AND date_of_order BETWEEN $2 AND $3
    `

	var income sql.NullFloat64
	err = db.QueryRow(
		ctx,
		query,
		idPanel,
		dateStart,
		dateEnd,
	).Scan(&income)
	if err != nil {
		return 0, fmt.Errorf("failed to calculate income: %w", err)
	}

	if !income.Valid {
		return 0, nil
	}

	return income.Float64, nil
}

func (s *Storage) OrdersByPanelId(
	ctx context.Context,
	idPanel int64,
	status string,
	count, offset int64,
	dateStart, dateEnd time.Time,
) ([]*entity.Order, error) {
	db, err := s.checkConnection(ctx)
	if err != nil {
		return nil, err
	}

	var args []any

	baseQuery := `
        SELECT 
            id, sum, status, date_of_order, valute,
            id_panel, id_user, id_bill, id_panel_owner
        FROM orders 
        WHERE id_panel = $1 
        AND date_of_order BETWEEN $2 AND $3
    `

	if status != "" {
		baseQuery += " AND status = $4 ORDER BY date_of_order DESC LIMIT $5 OFFSET $6"
		args = []any{idPanel, dateStart, dateEnd, status, count, offset}
	} else {
		baseQuery += " ORDER BY date_of_order DESC LIMIT $4 OFFSET $5"
		args = []any{idPanel, dateStart, dateEnd, count, offset}
	}

	rows, err := db.Query(ctx, baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get orders: %w", err)
	}
	defer rows.Close()

	var orders []*entity.Order

	for rows.Next() {
		var order entity.Order

		err := rows.Scan(
			&order.Id,
			&order.Sum,
			&order.Status,
			&order.DateOfOrder,
			&order.Valute,
			&order.IdPanel,
			&order.IdUser,
			&order.IdBill,
			&order.IdPanelOwner,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}

		orders = append(orders, &order)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return orders, nil
}

func (s *Storage) OrdersByPanelUserId(
	ctx context.Context,
	idUser string,
	status string,
	count, offset int64,
	dateStart, dateEnd time.Time,
) ([]*entity.Order, error) {
	db, err := s.checkConnection(ctx)
	if err != nil {
		return nil, err
	}

	var args []any

	baseQuery := `
        SELECT 
            id, sum, status, date_of_order, valute,
            id_panel, id_user, id_bill, id_panel_owner
        FROM orders 
        WHERE id_user = $1 
        AND date_of_order BETWEEN $2 AND $3
    `

	if status != "" {
		baseQuery += " AND status = $4 ORDER BY date_of_order DESC LIMIT $5 OFFSET $6"
		args = []any{idUser, dateStart, dateEnd, status, count, offset}
	} else {
		baseQuery += " ORDER BY date_of_order DESC LIMIT $4 OFFSET $5"
		args = []any{idUser, dateStart, dateEnd, count, offset}
	}

	rows, err := db.Query(ctx, baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get orders: %w", err)
	}
	defer rows.Close()

	var orders []*entity.Order

	for rows.Next() {
		var order entity.Order

		err := rows.Scan(
			&order.Id,
			&order.Sum,
			&order.Status,
			&order.DateOfOrder,
			&order.Valute,
			&order.IdPanel,
			&order.IdUser,
			&order.IdBill,
			&order.IdPanelOwner,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}

		orders = append(orders, &order)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return orders, nil
}
