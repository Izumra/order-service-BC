package orders

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/Izumra/order-service-BC/domain/dto"
	"github.com/Izumra/order-service-BC/domain/providers"
	"github.com/Izumra/order-service-BC/domain/savers"
	"github.com/Izumra/order-service-BC/domain/storage"
	voStatus "github.com/Izumra/order-service-BC/domain/value_objects/status"
)

var (
	ErrOrderNotCreated        = errors.New("Заказ не создан")
	ErrWrongData              = errors.New("Недействительные данные")
	ErrRejectOrder            = errors.New("Ошибка при отклонении заказа")
	ErrUpdateOrderStatus      = errors.New("Ошибка при обновлении статуса заказа")
	ErrGetOrderById           = errors.New("Ошибка при получении заказа с позициями")
	ErrGetPosesByOrderId      = errors.New("Ошибка при получении позиций заказа")
	ErrGetCountOrders         = errors.New("Ошибка при получении количества заказов с определенным статусом за период времени")
	ErrGetOrdersByPanelId     = errors.New("Ошибка при получении заказов панели")
	ErrGetOrdersByPanelUserId = errors.New("Ошибка при получении заказов пользователя")
)

type Service struct {
	log           *slog.Logger
	orderProvider providers.OrderProvider
	posProvider   providers.PositionProvider
	orderSaver    savers.OrderSaver
	posSaver      savers.PositionSaver
	uow           UnitOfWork
}

type UnitOfWork interface {
	Execute(ctx context.Context, fn func(tx storage.Transaction) error) error
}

func New(
	log *slog.Logger,
	orderProvider providers.OrderProvider,
	posProvider providers.PositionProvider,
	orderSaver savers.OrderSaver,
	posSaver savers.PositionSaver,
	uow UnitOfWork,
) *Service {
	return &Service{
		log:           log,
		orderProvider: orderProvider,
		posProvider:   posProvider,
		orderSaver:    orderSaver,
		posSaver:      posSaver,
		uow:           uow,
	}
}

// TODO: может быть сделать проверку сессии пользователя, но зачем несколько раз ее проверять
func (s *Service) AddOrder(ctx context.Context, orderData *dto.FullDataOrder) (uuid.UUID, error) {
	if orderData == nil {
		return uuid.Nil, ErrWrongData
	}

	var idOrder uuid.UUID
	AddOrderWithPosesTX := func(tx storage.Transaction) error {
		orderId, err := tx.Orders().AddOrder(ctx, orderData.Order)
		if err != nil {
			return ErrOrderNotCreated
		}

		for ind := range orderData.Positions {
			err := tx.Poses().AddPosToOrder(ctx, orderId, orderData.Positions[ind])
			if err != nil {
				return fmt.Errorf("Не удалось добавить позицию к заказу. Cause: %v", err)
			}

		}

		idOrder = orderId

		return nil
	}
	err := s.uow.Execute(ctx, AddOrderWithPosesTX)
	if err != nil {
		return uuid.Nil, err
	}

	return idOrder, nil
}

func (s *Service) UpdateOrderStatus(ctx context.Context, data dto.OrderKeys, status voStatus.Status) error {
	err := s.orderSaver.UpdateOrderStatus(ctx, data, status.ToString())
	if err != nil {
		return ErrUpdateOrderStatus
	}

	return nil
}

func (s *Service) RejectOrders(ctx context.Context, idPanel int64, data []uuid.UUID) error {
	if data == nil {
		return ErrWrongData
	}

	orderKeys := dto.OrderKeys{
		IdPanel: idPanel,
	}
	for ind := range data {
		orderKeys.Id = data[ind]
		if err := s.orderSaver.RejectOrder(ctx, orderKeys); err != nil {
			return ErrRejectOrder
		}
	}

	return nil
}

func (s *Service) OrderById(ctx context.Context, id uuid.UUID, idPanel int64) (dto.FullDataOrder, error) {
	var fdo dto.FullDataOrder

	order, err := s.orderProvider.OrderById(ctx, id.String(), idPanel)
	if err != nil {
		return fdo, ErrGetOrderById
	}

	fdo.Order = &order

	poses, err := s.posProvider.PosesByOrderId(ctx, id)
	if err != nil {
		return fdo, ErrGetPosesByOrderId
	}
	fdo.Positions = poses

	return fdo, nil
}

func (s *Service) CountOrdersByPanelId(ctx context.Context, idPanel int64, status voStatus.Status, dateStart, dateEnd time.Time) (int64, error) {
	count, err := s.orderProvider.CountOrdersByPanelId(ctx, idPanel, status.ToString(), dateStart, dateEnd)
	if err != nil {
		return 0, ErrGetCountOrders
	}

	return count, nil
}

func (s *Service) OrdersByPanelId(ctx context.Context, idPanel int64, status voStatus.Status, offset int64, count int64, dateStart, dateEnd time.Time) ([]dto.FullDataOrder, error) {
	orders, err := s.orderProvider.OrdersByPanelId(ctx, idPanel, status.ToString(), offset, count, dateStart, dateEnd)
	if err != nil {
		return nil, ErrGetOrdersByPanelId
	}

	ordersData := make([]dto.FullDataOrder, len(orders))

	for ind := range orders {
		ordersData[ind].Order = orders[ind]
		poses, err := s.posProvider.PosesByOrderId(ctx, orders[ind].Id)
		if err != nil {
			return nil, ErrGetPosesByOrderId
		}

		ordersData[ind].Positions = poses
	}

	return ordersData, nil
}

func (s *Service) OrdersByPanelUserId(ctx context.Context, idUser string, status voStatus.Status, offset int64, count int64, dateStart, dateEnd time.Time) ([]dto.FullDataOrder, error) {
	orders, err := s.orderProvider.OrdersByPanelUserId(ctx, idUser, status.ToString(), offset, count, dateStart, dateEnd)
	if err != nil {
		return nil, ErrGetOrdersByPanelUserId
	}

	ordersData := make([]dto.FullDataOrder, len(orders))

	for ind := range orders {
		ordersData[ind].Order = orders[ind]
		poses, err := s.posProvider.PosesByOrderId(ctx, orders[ind].Id)
		if err != nil {
			return nil, ErrGetPosesByOrderId
		}

		ordersData[ind].Positions = poses
	}

	return ordersData, nil
}

func (s *Service) SubscribePanelStats(ctx context.Context, idPanel int64, subscribeChan chan<- *dto.PanelStats) {
	stats := new(dto.PanelStats)
	dayOrders, err := s.orderProvider.OrdersByPanelId(
		ctx,
		idPanel,
		voStatus.Status(voStatus.Approved).ToString(),
		0,
		25,
		time.Now().Truncate(time.Hour*24),
		time.Now().Truncate(time.Hour*24).Add(time.Hour*24),
	)
	if err != nil {
		s.log.Error("Ошибка при получении количества заказов за день",
			slog.Any("idPanel", idPanel),
			slog.Any("error", err),
		)
		close(subscribeChan)
		return
	}

	dayClients := make(map[uuid.UUID]bool)
	for ind := range dayOrders {
		if dayOrders[ind].Status == voStatus.Approved {
			stats.DaySales++
			stats.DayIncome += int32(dayOrders[ind].Sum)
			dayClients[dayOrders[ind].IdUser] = true
		}
	}
	stats.DayClients = int32(len(dayClients))

	totalSuccess, err := s.orderProvider.CountOrdersByPanelId(
		ctx,
		idPanel,
		voStatus.Status(voStatus.Approved).ToString(),
		time.Time{},
		time.Time{},
	)
	if err != nil {
		s.log.Error("Ошибка при получении количества продаж за все время",
			slog.Any("error", idPanel),
			slog.Any("error", err),
		)
		close(subscribeChan)
		return
	}

	totalWaiting, err := s.orderProvider.CountOrdersByPanelId(
		ctx,
		idPanel,
		voStatus.Status(voStatus.Check).ToString(),
		time.Time{},
		time.Time{},
	)
	if err != nil {
		s.log.Error("Ошибка при получении количества заказов, ожидающих подтверждение, за все время",
			slog.Any("error", idPanel),
			slog.Any("error", err),
		)
		close(subscribeChan)
		return
	}

	totalOrders, err := s.orderProvider.CountOrdersByPanelId(
		ctx,
		idPanel,
		voStatus.Status(voStatus.Check).ToString(),
		time.Time{},
		time.Time{},
	)
	if err != nil {
		s.log.Error("Ошибка при получении количества заказов за все время",
			slog.Any("error", idPanel),
			slog.Any("error", err),
		)
		close(subscribeChan)
		return
	}

	yesterdayIncome, err := s.orderProvider.IncomeByPanelId(
		ctx,
		idPanel,
		time.Now().Truncate(time.Hour*48),
		time.Now().Truncate(time.Hour*48).Add(time.Hour*24),
	)
	if err != nil {
		s.log.Error("Ошибка при получении прибыли за вчерашний день",
			slog.Any("error", idPanel),
			slog.Any("error", err),
		)
		close(subscribeChan)
		return
	}

	weekIncome, err := s.orderProvider.IncomeByPanelId(
		ctx,
		idPanel,
		time.Now().Truncate(time.Hour*168),
		time.Now().Truncate(time.Hour*168).Add(time.Hour*168),
	)
	if err != nil {
		s.log.Error("Ошибка при получении прибыли за последнюю неделю день",
			slog.Any("error", idPanel),
			slog.Any("error", err),
		)
		close(subscribeChan)
		return
	}

	monthIncome, err := s.orderProvider.IncomeByPanelId(
		ctx,
		idPanel,
		time.Now().Truncate(time.Hour*168),
		time.Now().Truncate(time.Hour*168).Add(time.Hour*168),
	)
	if err != nil {
		s.log.Error("Ошибка при получении прибыли за последнюю неделю день",
			slog.Any("error", idPanel),
			slog.Any("error", err),
		)
		close(subscribeChan)
		return
	}

	stats.WeekIncome = int32(weekIncome)
	stats.YesterdaySum = int32(yesterdayIncome)
	stats.MonthIncome = int32(monthIncome)
	stats.SumSalesPerMonthDay = nil
	stats.LastOrders = nil
	stats.TotalOrders = totalOrders
	stats.TotalSuccess = totalSuccess
	stats.TotalWaiting = int32(totalWaiting)

	// TODO: доделать систему статистики, скорее всего неправильно раскидал даты
	subscribeChan <- stats
}
