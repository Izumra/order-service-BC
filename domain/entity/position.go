package entity

import (
	"github.com/Izumra/order-service-BC/domain/value_objects/valute"
	"github.com/google/uuid"
)

type Position struct {
	Id          uuid.UUID
	IdOrder     uuid.UUID
	Title       string
	Costs       float64
	Valute      valute.Valute
	IdProduct   int64
	Link        string
	PreviewLink string
}
