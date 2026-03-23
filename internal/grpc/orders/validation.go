package orders

import (
	"time"

	"github.com/Izumra/order-service-BC/domain/dto"
	"github.com/Izumra/order-service-BC/domain/entity"
	ordersv1 "github.com/Izumra/order-service-BC/gen/order"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func checkDateFormat(date string) error {
	_, err := time.Parse("2006-01-02 15:04:05", date)
	return err
}

func validateOrdersByPanelIdReq(req *ordersv1.OrdersByPanelIdReq) error {
	if req.IdPanel <= 0 {
		return status.Error(codes.InvalidArgument, "Недопустимое значение для идентификатора панели")
	}

	if req.DateStart != nil && checkDateFormat(req.GetDateStart()) != nil {
		return status.Error(codes.InvalidArgument, "Недопустимый формат даты начала периода выборки")
	}

	if req.DateEnd != nil && checkDateFormat(req.GetDateEnd()) != nil {
		return status.Error(codes.InvalidArgument, "Недопустимый формат даты окончания периода выборки")
	}

	return nil
}

func validateOrdersByPanelUserIdReq(req *ordersv1.OrdersByPanelUserIdReq) error {
	_, err := uuid.Parse(req.IdUser)
	if req.IdUser == "" || err != nil {
		return status.Error(codes.InvalidArgument, "Недопустимое значение для идентификатора пользователя панели")
	}

	if req.DateStart != nil && checkDateFormat(req.GetDateStart()) != nil {
		return status.Error(codes.InvalidArgument, "Недопустимый формат даты начала периода выборки")
	}

	if req.DateEnd != nil && checkDateFormat(req.GetDateEnd()) != nil {
		return status.Error(codes.InvalidArgument, "Недопустимый формат даты окончания периода выборки")
	}

	return nil
}

func validateOrderByIdReq(req *ordersv1.OrderByIdReq) (uuid.UUID, error) {
	if req.IdPanel <= 0 {
		return uuid.Nil, status.Error(codes.InvalidArgument, "Недопустимое значение для идентификатора панели")
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return uuid.Nil, status.Error(codes.InvalidArgument, "Идентификатор заказа должен быть бормата UUID")
	}

	return id, nil
}

func validateAddOrderReq(req *ordersv1.AddOrderReq) (*dto.FullDataOrder, error) {
	orderData := new(dto.FullDataOrder)
	orderData.Positions = make([]entity.Position, 0)

	if req.IdPanel <= 0 {
		return nil, status.Error(codes.InvalidArgument, "Недопустимое значение для идентификатора панели")
	}
	orderData.Order.IdPanel = req.IdPanel

	if req.IdBill <= 0 {
		return nil, status.Error(codes.InvalidArgument, "Недопустимое значение для идентификатора счета получателя")
	}
	orderData.Order.IdBill = req.IdBill

	idUser, err := uuid.Parse(req.IdUser)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Недопустимое значение для идентификатора покупателя")
	}
	orderData.Order.IdUser = idUser

	idPanelOwner, err := uuid.Parse(req.IdPanelOwner)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Недопустимое значение для идентификатора владельца панели")
	}
	orderData.Order.IdPanelOwner = idPanelOwner

	dateOfOrder, err := time.Parse("2006-01-02 15:04:05", req.GetDateOfOrder())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Недопустимый формат даты заказа")
	}
	orderData.Order.DateOfOrder = dateOfOrder

	if req.Sum <= 0 {
		return nil, status.Error(codes.InvalidArgument, "Недопустимое значение для суммы заказа")
	}
	orderData.Order.Sum = req.Sum

	if len(req.Positions) == 0 {
		return nil, status.Error(codes.InvalidArgument, "Корзина заказа не может быть пустой")
	}

	poses := make([]entity.Position, 0)
	for _, pos := range req.Positions {
		poses = append(poses, entity.Position{
			Title:       pos.Title,
			Costs:       pos.Costs,
			IdProduct:   pos.IdProduct,
			Link:        pos.Link,
			PreviewLink: pos.PreviewLink,
		})
	}
	orderData.Positions = poses

	return orderData, nil
}

func validatetUpdateOrderStatusReq(req *ordersv1.UpdateOrderStatusReq) (uuid.UUID, error) {
	if req.IdPanel <= 0 {
		return uuid.Nil, status.Error(codes.InvalidArgument, "Недопустимое значение для идентификатора панели")
	}

	id, err := uuid.Parse(req.IdOrder)
	if err != nil {
		return uuid.Nil, status.Error(codes.InvalidArgument, "Недопустимое значение для идентификатора заказа")
	}

	return id, nil
}

func validateRejectOrders(req *ordersv1.RejectOrdersReq) ([]uuid.UUID, error) {
	if req.IdPanel <= 0 {
		return nil, status.Error(codes.InvalidArgument, "Недопустимое значение для идентификатора панели")
	}

	idies := make([]uuid.UUID, 0)
	for _, id := range req.IdiesOrders {
		id, err := uuid.Parse(id)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "Недопустимое значение для идентификатора заказа")
		}

		idies = append(idies, id)
	}

	return idies, nil
}

func validatePanelStats(req *ordersv1.PanelStatsReq) error {
	if req.IdPanel <= 0 {
		return status.Error(codes.InvalidArgument, "Недопустимое значение для идентификатора панели")
	}

	return nil
}
