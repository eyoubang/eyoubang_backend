package service

import (
	"context"
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
	"time"
)

type OrderService struct {
	repo      *repository.OrderRepository
	riderRepo *repository.RiderRepository
}

func NewOrderService(repo *repository.OrderRepository, riderRepo *repository.RiderRepository) *OrderService {
	return &OrderService{repo: repo, riderRepo: riderRepo}
}

func (s *OrderService) Create(order *model.Order) error {
	// 计算价格
	order.AmountFen = CalcOrderPrice(order.DistanceMeter, 5.0, false) // 简化：默认重量5kg，非夜间
	order.Status = model.OrderStatusPending
	return s.repo.Create(order)
}

func (s *OrderService) List(uid uint, role string, status string, page, size int) ([]model.Order, error) {
	return s.repo.ListByUserID(uid, role, status, page, size)
}

func (s *OrderService) Get(id uint) (*model.Order, error) {
	return s.repo.FindByID(id)
}

func (s *OrderService) ListEvents(orderID uint) ([]model.OrderEvent, error) {
	return s.repo.ListEvents(orderID)
}

func (s *OrderService) Cancel(id, uid uint) error {
	order, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if order.UserID != uid {
		return model.ErrForbidden
	}
	if !CanTransitOrder(order.Status, model.OrderStatusCanceled) {
		return model.ErrInvalidStatus
	}
	from := order.Status
	order.Status = model.OrderStatusCanceled
	if err := s.repo.Update(order); err != nil {
		return err
	}
	return s.repo.CreateEvent(&model.OrderEvent{
		OrderID:      order.ID,
		FromStatus:   from,
		ToStatus:     model.OrderStatusCanceled,
		OperatorID:   uid,
		OperatorRole: model.RoleUser,
		Note:         "user canceled",
	})
}

func (s *OrderService) Accept(id, courierID uint) error {
	order, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if !CanTransitOrder(order.Status, model.OrderStatusAssigned) {
		return model.ErrInvalidStatus
	}
	from := order.Status
	order.Status = model.OrderStatusAssigned
	order.CourierUserID = courierID
	if err := s.repo.Update(order); err != nil {
		return err
	}
	return s.repo.CreateEvent(&model.OrderEvent{
		OrderID:      order.ID,
		FromStatus:   from,
		ToStatus:     model.OrderStatusAssigned,
		OperatorID:   courierID,
		OperatorRole: model.RoleCourier,
		Note:         "courier accepted",
	})
}

func (s *OrderService) UpdateStatus(id, courierID uint, status string) error {
	order, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if order.CourierUserID != courierID {
		return model.ErrForbidden
	}
	if !CanTransitOrder(order.Status, status) {
		return model.ErrInvalidStatus
	}
	from := order.Status
	order.Status = status
	if err := s.repo.Update(order); err != nil {
		return err
	}
	return s.repo.CreateEvent(&model.OrderEvent{
		OrderID:      order.ID,
		FromStatus:   from,
		ToStatus:     status,
		OperatorID:   courierID,
		OperatorRole: model.RoleCourier,
		Note:         "courier updated status",
	})
}

func (s *OrderService) AutoDispatch(orderID uint) error {
	// 简单实现：找到最近的在线骑手（这里只演示逻辑）
	riders, err := s.riderRepo.FindOnlineRiders(context.Background())
	if err != nil || len(riders) == 0 {
		return nil // 无骑手
	}
	// ... 派单逻辑 ...
	return nil
}

// 辅助函数
var orderTransitions = map[string]map[string]bool{
	model.OrderStatusPending: {
		model.OrderStatusAssigned: true,
		model.OrderStatusCanceled: true,
	},
	model.OrderStatusAssigned: {
		model.OrderStatusPickedUp: true,
		model.OrderStatusCanceled: true,
	},
	model.OrderStatusPickedUp: {
		model.OrderStatusDelivered: true,
	},
	model.OrderStatusDelivered: {
		model.OrderStatusFinished: true,
	},
}

func CanTransitOrder(from, to string) bool {
	next, ok := orderTransitions[from]
	if !ok {
		return false
	}
	return next[to]
}

func CalcOrderPrice(distanceMeter, weightKG float64, night bool) int64 {
	base := int64(800)
	distance := int64(distanceMeter / 1000 * 200)
	weight := int64(weightKG * 100)
	nightExtra := int64(0)
	if night {
		nightExtra = 300
	}
	total := base + distance + weight + nightExtra
	if total < 800 {
		total = 800
	}
	return total
}
