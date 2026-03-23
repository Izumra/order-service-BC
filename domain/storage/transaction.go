package storage

import "github.com/Izumra/order-service-BC/domain/repositories"

type Transaction interface {
	Orders() repositories.OrderRep
	Poses() repositories.PosRep
}
