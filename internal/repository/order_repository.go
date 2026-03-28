package repository

import (
	"errands-backend/internal/model"

	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(order *model.Order) error {
	return r.db.Create(order).Error
}

func (r *OrderRepository) FindByID(id uint) (*model.Order, error) {
	var order model.Order
	err := r.db.First(&order, id).Error
	return &order, err
}

func (r *OrderRepository) Update(order *model.Order) error {
	return r.db.Save(order).Error
}

func (r *OrderRepository) ListByUserID(uid uint, role string, status string, page, size int) ([]model.Order, error) {
	tx := r.db.Model(&model.Order{}).Order("id desc")
	if role == model.RoleUser {
		tx = tx.Where("user_id = ?", uid)
	} else if role == model.RoleCourier {
		tx = tx.Where("courier_user_id = ?", uid)
	}
	if status != "" {
		tx = tx.Where("status = ?", status)
	}
	var list []model.Order
	err := tx.Offset((page - 1) * size).Limit(size).Find(&list).Error
	return list, err
}

func (r *OrderRepository) CreateEvent(event *model.OrderEvent) error {
	return r.db.Create(event).Error
}

func (r *OrderRepository) ListEvents(orderID uint) ([]model.OrderEvent, error) {
	var list []model.OrderEvent
	err := r.db.Where("order_id = ?", orderID).Order("id asc").Find(&list).Error
	return list, err
}

func (r *OrderRepository) FindPendingOrders() ([]model.Order, error) {
	var list []model.Order
	err := r.db.Where("status = ?", model.OrderStatusPending).Find(&list).Error
	return list, err
}
