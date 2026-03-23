package providers

import (
	"context"

	"github.com/Izumra/order-service-BC/domain/entity"
	"github.com/google/uuid"
)

type PositionProvider interface {
	PosesByOrderId(ctx context.Context, idOrder uuid.UUID) ([]entity.Position, error)
}
