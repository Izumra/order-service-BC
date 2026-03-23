package savers

import (
	"context"

	"github.com/Izumra/order-service-BC/domain/entity"
	"github.com/google/uuid"
)

type PositionSaver interface {
	AddPosToOrder(ctx context.Context, idOrder uuid.UUID, pos entity.Position) error
}
