package orders

import (
	"context"
	"log"
	"time"

	"github.com/Izumra/order-service-BC/domain/dto"
	"github.com/Izumra/order-service-BC/domain/entity"
	voStatus "github.com/Izumra/order-service-BC/domain/value_objects/status"
	"github.com/Izumra/order-service-BC/domain/value_objects/valute"
	ordersv1 "github.com/Izumra/order-service-BC/gen/order"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Service interface {
	AddOrder(ctx context.Context, orderData *dto.FullDataOrder) (uuid.UUID, error)
	UpdateOrderStatus(ctx context.Context, data dto.OrderKeys, status voStatus.Status) error
	RejectOrders(ctx context.Context, idPanel int64, data []uuid.UUID) error

	OrderById(ctx context.Context, id uuid.UUID, idPanel int64) (dto.FullDataOrder, error)
	CountOrdersByPanelId(ctx context.Context, idPanel int64, status voStatus.Status, dateStart, dateEnd time.Time) (int64, error)
	OrdersByPanelId(ctx context.Context, idPanel int64, status voStatus.Status, offset int64, count int64, dateStart, dateEnd time.Time) ([]dto.FullDataOrder, error)
	OrdersByPanelUserId(ctx context.Context, idUser string, status voStatus.Status, offset int64, count int64, dateStart, dateEnd time.Time) ([]dto.FullDataOrder, error)
	SubscribePanelStats(ctx context.Context, idPanel int64, subscribeChan chan<- *dto.PanelStats)
}

type OrdersAPI struct {
	ordersv1.UnimplementedOrdersServer
	service Service
}

func RegOrdersAPI(server *grpc.Server, service Service) {
	ordersv1.RegisterOrdersServer(server, &OrdersAPI{
		service: service,
	})
}

func (oapi *OrdersAPI) CountOrdersByPanelId(ctx context.Context, req *ordersv1.OrdersByPanelIdReq) (*ordersv1.CountOrdersByPanelIdResp, error) {
	log.Println("\nCountOrdersByPanelId", req.IdPanel)
	if err := validateOrdersByPanelIdReq(req); err != nil {
		return nil, err
	}

	dateStart, _ := time.Parse("2006-01-02 15:04:05", req.GetDateStart())
	dateEnd, _ := time.Parse("2006-01-02 15:04:05", req.GetDateEnd())

	count, err := oapi.service.CountOrdersByPanelId(ctx, req.IdPanel, statusGlobalToLocal(req.Status), dateStart, dateEnd)
	if err != nil {
		return nil, status.Error(codes.Internal, "Ошибка при получении количества заказов")
	}

	return &ordersv1.CountOrdersByPanelIdResp{
		Count: count,
	}, nil
}

func (oapi *OrdersAPI) OrdersByPanelId(ctx context.Context, req *ordersv1.OrdersByPanelIdReq) (*ordersv1.OrdersByPanelIdResp, error) {
	if err := validateOrdersByPanelIdReq(req); err != nil {
		return nil, err
	}

	dateStart, _ := time.Parse("2006-01-02 15:04:05", req.GetDateStart())
	dateEnd, _ := time.Parse("2006-01-02 15:04:05", req.GetDateEnd())

	ordersData, err := oapi.service.OrdersByPanelId(ctx, req.IdPanel, statusGlobalToLocal(req.Status), req.GetOffset(), req.GetCount(), dateStart, dateEnd)
	if err != nil {
		return nil, status.Error(codes.Internal, "Ошибка при получении списка заказов")
	}

	transformedOrders := make([]*ordersv1.Order, len(ordersData))
	for ind := range ordersData {
		transformedOrders[ind] = localOrderToGlobal(ordersData[ind].Order, ordersData[ind].Positions)
	}

	return &ordersv1.OrdersByPanelIdResp{
		Orders: transformedOrders,
		Count:  req.GetCount(),
		Offset: req.GetOffset(),
	}, nil
}

func (oapi *OrdersAPI) OrdersByPanelUserId(ctx context.Context, req *ordersv1.OrdersByPanelUserIdReq) (*ordersv1.OrdersByPanelUserIdResp, error) {
	if err := validateOrdersByPanelUserIdReq(req); err != nil {
		return nil, err
	}

	dateStart, _ := time.Parse("2006-01-02 15:04:05", req.GetDateStart())
	dateEnd, _ := time.Parse("2006-01-02 15:04:05", req.GetDateEnd())

	ordersData, err := oapi.service.OrdersByPanelUserId(ctx, req.IdUser, statusGlobalToLocal(req.Status), req.GetOffset(), req.GetCount(), dateStart, dateEnd)
	if err != nil {
		return nil, status.Error(codes.Internal, "Ошибка при получении списка заказов")
	}

	transformedOrders := make([]*ordersv1.Order, len(ordersData))
	for ind := range ordersData {
		transformedOrders[ind] = localOrderToGlobal(ordersData[ind].Order, ordersData[ind].Positions)
	}

	return &ordersv1.OrdersByPanelUserIdResp{
		Orders: transformedOrders,
		Count:  req.GetCount(),
		Offset: req.GetOffset(),
	}, nil
}

func (oapi *OrdersAPI) OrderByPanelId(ctx context.Context, req *ordersv1.OrderByIdReq) (*ordersv1.OrderByIdResp, error) {
	id, err := validateOrderByIdReq(req)
	if err != nil {
		return nil, err
	}

	orderData, err := oapi.service.OrderById(ctx, id, req.IdPanel)
	if err != nil {
		return nil, status.Error(codes.Internal, "Ошибка при получении данных о заказе")
	}

	return &ordersv1.OrderByIdResp{
		Order: localOrderToGlobal(orderData.Order, orderData.Positions),
	}, nil
}

func (oapi *OrdersAPI) AddOrder(ctx context.Context, req *ordersv1.AddOrderReq) (*ordersv1.AddOrderResp, error) {
	orderData, err := validateAddOrderReq(req)
	if err != nil {
		return nil, err
	}

	id, err := oapi.service.AddOrder(ctx, orderData)
	if err != nil {
		return nil, status.Error(codes.Internal, "Ошибка при создании заказа")
	}

	return &ordersv1.AddOrderResp{
		Id: id.String(),
	}, nil
}

func (oapi *OrdersAPI) UpdateOrderStatus(ctx context.Context, req *ordersv1.UpdateOrderStatusReq) (*emptypb.Empty, error) {
	id, err := validatetUpdateOrderStatusReq(req)
	if err != nil {
		return nil, err
	}

	var data dto.OrderKeys
	data.Id = id
	data.IdPanel = req.GetIdPanel()

	err = oapi.service.UpdateOrderStatus(ctx, data, statusGlobalToLocal(req.Status))
	if err != nil {
		return nil, status.Error(codes.Internal, "Ошибка при обновлении статуса заказа")
	}

	return nil, nil
}

func (oapi *OrdersAPI) RejectOrders(ctx context.Context, req *ordersv1.RejectOrdersReq) (*emptypb.Empty, error) {
	idies, err := validateRejectOrders(req)
	if err != nil {
		return nil, err
	}

	err = oapi.service.RejectOrders(ctx, req.IdPanel, idies)
	if err != nil {
		return nil, status.Error(codes.Internal, "Ошибка при отклонении заказов")
	}

	return nil, nil
}

func (oapi *OrdersAPI) PanelStats(req *ordersv1.PanelStatsReq, stream ordersv1.Orders_PanelStatsServer) error {
	if err := validatePanelStats(req); err != nil {
		return err
	}

	statsChan := make(chan *dto.PanelStats)

	go oapi.service.SubscribePanelStats(stream.Context(), req.GetIdPanel(), statsChan)

	for stats := range statsChan {
		if err := stream.Send(localStatsToGlobal(stats)); err != nil {
			return status.Error(codes.DeadlineExceeded, "Ошибка при обновлении статистики")
		}
	}

	return nil
}

func statusGlobalToLocal(status ordersv1.Status) voStatus.Status {
	switch status {
	case ordersv1.Status_APPROVED:
		return voStatus.Approved
	case ordersv1.Status_CREATED:
		return voStatus.Created
	case ordersv1.Status_REJECTED:
		return voStatus.Rejected
	case ordersv1.Status_CHECK:
		return voStatus.Check
	default:
		return voStatus.Rejected
	}
}

func statusLocalToGlobal(status voStatus.Status) ordersv1.Status {
	switch status {
	case voStatus.Approved:
		return ordersv1.Status_APPROVED
	case voStatus.Created:
		return ordersv1.Status_CREATED
	case voStatus.Rejected:
		return ordersv1.Status_REJECTED
	case voStatus.Check:
		return ordersv1.Status_CHECK
	default:
		return ordersv1.Status_REJECTED
	}
}

func valuteToCurrency(data valute.Valute) ordersv1.Currency {
	switch data {
	case valute.RUB:
		return ordersv1.Currency_RUB
	case valute.USD:
		return ordersv1.Currency_USD
	default:
		return ordersv1.Currency_RUB
	}
}

func currencyToValute(data ordersv1.Currency) valute.Valute {
	switch data {
	case ordersv1.Currency_RUB:
		return valute.RUB
	case ordersv1.Currency_USD:
		return valute.USD
	default:
		return valute.RUB
	}
}

func localOrderToGlobal(orderData *entity.Order, positions []entity.Position) *ordersv1.Order {
	if orderData == nil {
		return nil
	}

	poses := make([]*ordersv1.Position, len(positions))
	for ind := range positions {
		poses[ind] = &ordersv1.Position{
			Id:          positions[ind].Id.String(),
			IdOrder:     positions[ind].IdOrder.String(),
			Title:       positions[ind].Title,
			Costs:       positions[ind].Costs,
			Currency:    valuteToCurrency(positions[ind].Valute),
			IdProduct:   positions[ind].IdProduct,
			Link:        positions[ind].Link,
			PreviewLink: positions[ind].PreviewLink,
		}
	}

	return &ordersv1.Order{
		Id:           orderData.Id.String(),
		Sum:          orderData.Sum,
		Status:       statusLocalToGlobal(orderData.Status),
		DateOfOrder:  orderData.DateOfOrder.String(),
		Currency:     valuteToCurrency(orderData.Valute),
		IdPanel:      orderData.IdPanel,
		IdUser:       orderData.IdUser.String(),
		IdBill:       orderData.IdBill,
		IdPanelOwner: orderData.IdPanelOwner.String(),
		Positions:    poses,
	}
}

func localStatsToGlobal(stats *dto.PanelStats) *ordersv1.PanelStatsResp {
	converted := new(ordersv1.PanelStatsResp)
	converted.SumSalesPerMonthDay = make(map[string]int32)
	for key, val := range stats.SumSalesPerMonthDay {
		converted.SumSalesPerMonthDay[key] = val
	}

	converted.LastOrders = make([]*ordersv1.Order, len(stats.LastOrders))
	for ind := range stats.LastOrders {
		converted.LastOrders[ind] = localOrderToGlobal(stats.LastOrders[ind].Order, stats.LastOrders[ind].Positions)
	}

	converted.YesterdaySum = stats.YesterdaySum
	converted.DayIncome = stats.DayIncome
	converted.DaySales = stats.DaySales
	converted.DayClients = stats.DayClients
	converted.WeekIncome = stats.WeekIncome
	converted.MonthIncome = stats.MonthIncome
	converted.FullIncome = stats.FullIncome
	converted.TotalOrders = stats.TotalOrders
	converted.TotalWaiting = stats.TotalWaiting
	converted.TotalSuccess = stats.TotalSuccess

	return converted
}
