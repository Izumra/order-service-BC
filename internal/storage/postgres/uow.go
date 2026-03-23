package postgres

import (
	"context"
	"fmt"

	"github.com/Izumra/order-service-BC/domain/repositories"
	"github.com/Izumra/order-service-BC/domain/storage"
	"github.com/jackc/pgx/v5"
)

type pgTransaction struct {
	tx pgx.Tx

	OrderRep repositories.OrderRep
	PosRep   repositories.PosRep
}

func (pgt *pgTransaction) Orders() repositories.OrderRep {
	return pgt.OrderRep
}

func (pgt *pgTransaction) Poses() repositories.PosRep {
	return pgt.PosRep
}

type PGUnitOfWork struct {
	storage *Storage
}

func NewUOW(db *Storage) *PGUnitOfWork {
	return &PGUnitOfWork{
		storage: db,
	}
}

func (u *PGUnitOfWork) Execute(ctx context.Context, fn func(tx storage.Transaction) error) error {
	dbTx, err := u.storage.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	tx := &pgTransaction{
		tx:       dbTx,
		OrderRep: u.storage,
		PosRep:   u.storage,
	}

	if err := fn(tx); err != nil {
		dbTx.Rollback(ctx)
		return err
	}

	if err := dbTx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}
