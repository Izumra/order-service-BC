package entity

import (
	"time"

	"github.com/Izumra/order-service-BC/domain/value_objects/status"
	"github.com/Izumra/order-service-BC/domain/value_objects/valute"
	"github.com/google/uuid"
)

type Order struct {
	Id           uuid.UUID
	Sum          float64
	Status       status.Status
	DateOfOrder  time.Time
	Valute       valute.Valute
	IdPanel      int64
	IdUser       uuid.UUID
	IdBill       int64
	IdPanelOwner uuid.UUID
}
