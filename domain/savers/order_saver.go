package savers

import (
	"context"
	"time"

	"github.com/Izumra/order-service-BC/domain/dto"
	"github.com/Izumra/order-service-BC/domain/entity"
	"github.com/google/uuid"
)

type OrderSaver interface {
	AddOrder(ctx context.Context, order *entity.Order) (uuid.UUID, error)
	UpdateOrderStatus(ctx context.Context, data dto.OrderKeys, status string) error
	RejectOrder(ctx context.Context, data dto.OrderKeys) error
	DeleteRejectedOrders(ctx context.Context, dateStart, dateEnd time.Time) error
}
