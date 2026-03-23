package dto

import (
	"time"

	"github.com/Izumra/order-service-BC/domain/value_objects/status"
	"github.com/google/uuid"
)

type Order struct {
	Id          uuid.UUID
	Sum         float64
	Status      status.Status
	DateOfOrder time.Time
	BuyerData   string
	BillData    string
}
