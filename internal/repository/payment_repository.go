package repository

import (
	"errands-backend/internal/model"

	"gorm.io/gorm"
)

type PaymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Create(payment *model.Payment) error {
	return r.db.Create(payment).Error
}

func (r *PaymentRepository) FindByOrderID(orderID uint) (*model.Payment, error) {
	var p model.Payment
	err := r.db.Where("order_id = ?", orderID).First(&p).Error
	return &p, err
}

func (r *PaymentRepository) FindByOutTradeNo(no string) (*model.Payment, error) {
	var p model.Payment
	err := r.db.Where("out_trade_no = ?", no).First(&p).Error
	return &p, err
}

func (r *PaymentRepository) Update(payment *model.Payment) error {
	return r.db.Save(payment).Error
}

func (r *PaymentRepository) FindByOrderIDs(orderIDs []uint) ([]model.Payment, error) {
	if len(orderIDs) == 0 {
		return []model.Payment{}, nil
	}
	var list []model.Payment
	err := r.db.Where("order_id IN ?", orderIDs).Find(&list).Error
	return list, err
}

func (r *PaymentRepository) CountUnpaidByUserID(userID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.Payment{}).
		Joins("JOIN orders ON orders.id = payments.order_id").
		Where("orders.user_id = ?", userID).
		Where("payments.status = ?", model.PaymentStatusUnpaid).
		Count(&count).Error
	return count, err
}
