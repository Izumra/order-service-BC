package providers

import (
	"context"
	"time"

	"github.com/Izumra/order-service-BC/domain/entity"
)

type OrderProvider interface {
	OrderById(ctx context.Context, id string, idPanel int64) (entity.Order, error)
	CountOrdersByPanelId(ctx context.Context, idPanel int64, status string, dateStart, dateEnd time.Time) (int64, error)
	IncomeByPanelId(ctx context.Context, idPanel int64, dateStart, dateEnd time.Time) (float64, error)
	OrdersByPanelId(ctx context.Context, idPanel int64, status string, offset int64, count int64, dateStart, dateEnd time.Time) ([]*entity.Order, error)
	OrdersByPanelUserId(ctx context.Context, idUser string, status string, offset int64, count int64, dateStart, dateEnd time.Time) ([]*entity.Order, error)
	// PanelStats(ctx context.Context, idPanel int64) (dto.PanelStats, error)
}
