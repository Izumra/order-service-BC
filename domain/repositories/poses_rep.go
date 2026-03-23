package repositories

import (
	"github.com/Izumra/order-service-BC/domain/providers"
	"github.com/Izumra/order-service-BC/domain/savers"
)

type PosRep interface {
	providers.PositionProvider
	savers.PositionSaver
}
