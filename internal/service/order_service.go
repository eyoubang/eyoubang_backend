package service

import (
	"context"
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
	"strings"
)

type OrderService struct {
	repo      *repository.OrderRepository
	riderRepo *repository.RiderRepository
}

func NewOrderService(repo *repository.OrderRepository, riderRepo *repository.RiderRepository) *OrderService {
	return &OrderService{repo: repo, riderRepo: riderRepo}
}

func (s *OrderService) Create(order *model.Order) error {
	if err := validateOrder(order); err != nil {
		return err
	}
	order.AmountFen = CalcOrderPrice(order.DistanceMeter, 5.0, false)
	order.Status = model.OrderStatusPending
	if err := s.repo.Create(order); err != nil {
		return err
	}
	return s.repo.CreateEvent(&model.OrderEvent{
		OrderID:      order.ID,
		FromStatus:   "",
		ToStatus:     model.OrderStatusPending,
		OperatorID:   order.UserID,
		OperatorRole: model.RoleUser,
		Note:         "order created",
	})
}

func (s *OrderService) List(uid uint, role string, status string, page, size int) ([]model.Order, error) {
	return s.repo.ListByUserID(uid, role, status, page, size)
}

func (s *OrderService) Get(id uint) (*model.Order, error) {
	return s.repo.FindByID(id)
}

func (s *OrderService) GetForUser(id, uid uint, role string) (*model.Order, error) {
	order, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if err := ensureOrderAccess(order, uid, role); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *OrderService) ListEvents(orderID uint) ([]model.OrderEvent, error) {
	return s.repo.ListEvents(orderID)
}

func (s *OrderService) ListEventsForUser(orderID, uid uint, role string) ([]model.OrderEvent, error) {
	order, err := s.GetForUser(orderID, uid, role)
	if err != nil {
		return nil, err
	}
	return s.repo.ListEvents(order.ID)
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
	status = strings.TrimSpace(status)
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

func (s *OrderService) AutoDispatch(orderID, requesterID uint) error {
	order, err := s.repo.FindByID(orderID)
	if err != nil {
		return err
	}
	if order.UserID != requesterID {
		return model.ErrForbidden
	}
	if order.Status != model.OrderStatusPending || order.CourierUserID != 0 {
		return model.ErrInvalidStatus
	}
	riders, err := s.riderRepo.FindOnlineRiders(context.Background())
	if err != nil {
		return err
	}
	if len(riders) == 0 {
		return conflictf("no online couriers available")
	}
	from := order.Status
	order.Status = model.OrderStatusAssigned
	order.CourierUserID = riders[0]
	if err := s.repo.Update(order); err != nil {
		return err
	}
	return s.repo.CreateEvent(&model.OrderEvent{
		OrderID:      order.ID,
		FromStatus:   from,
		ToStatus:     model.OrderStatusAssigned,
		OperatorID:   requesterID,
		OperatorRole: model.RoleUser,
		Note:         "auto dispatch assigned courier",
	})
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

func validateOrder(order *model.Order) error {
	order.PickupAddress = strings.TrimSpace(order.PickupAddress)
	order.DropoffAddress = strings.TrimSpace(order.DropoffAddress)
	order.GoodsDesc = strings.TrimSpace(order.GoodsDesc)
	order.Remark = strings.TrimSpace(order.Remark)
	if order.PickupAddress == "" || order.DropoffAddress == "" || order.GoodsDesc == "" {
		return badRequestf("pickup_address, dropoff_address and goods_desc are required")
	}
	if len(order.PickupAddress) > 255 || len(order.DropoffAddress) > 255 || len(order.GoodsDesc) > 255 || len(order.Remark) > 255 {
		return badRequestf("order fields are too long")
	}
	if order.DistanceMeter <= 0 {
		return badRequestf("distance_meter must be greater than 0")
	}
	if order.PickupLat < -90 || order.PickupLat > 90 || order.DropoffLat < -90 || order.DropoffLat > 90 || order.PickupLng < -180 || order.PickupLng > 180 || order.DropoffLng < -180 || order.DropoffLng > 180 {
		return badRequestf("invalid latitude or longitude")
	}
	return nil
}

func ensureOrderAccess(order *model.Order, uid uint, role string) error {
	switch role {
	case model.RoleUser:
		if order.UserID != uid {
			return model.ErrForbidden
		}
	case model.RoleCourier:
		if order.CourierUserID != 0 && order.CourierUserID != uid {
			return model.ErrForbidden
		}
	default:
		return model.ErrForbidden
	}
	return nil
}
