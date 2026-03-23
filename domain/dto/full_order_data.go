package dto

import "github.com/Izumra/order-service-BC/domain/entity"

type FullDataOrder struct {
	Order     *entity.Order
	Positions []entity.Position
}
