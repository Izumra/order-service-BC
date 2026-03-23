package repositories

import (
	"github.com/Izumra/order-service-BC/domain/providers"
	"github.com/Izumra/order-service-BC/domain/savers"
)

type OrderRep interface {
	savers.OrderSaver
	providers.OrderProvider
}
