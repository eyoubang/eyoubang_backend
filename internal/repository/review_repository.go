package repository

import (
	"errands-backend/internal/model"

	"gorm.io/gorm"
)

type ReviewRepository struct {
	db *gorm.DB
}

func NewReviewRepository(db *gorm.DB) *ReviewRepository {
	return &ReviewRepository{db: db}
}

func (r *ReviewRepository) Create(review *model.Review) error {
	return r.db.Create(review).Error
}

func (r *ReviewRepository) FindByOrderID(orderID uint) (*model.Review, error) {
	var review model.Review
	err := r.db.Where("order_id = ?", orderID).First(&review).Error
	return &review, err
}

func (r *ReviewRepository) ListByCourierID(courierID uint) ([]model.Review, error) {
	var list []model.Review
	err := r.db.Where("courier_user_id = ?", courierID).Order("id desc").Find(&list).Error
	return list, err
}

func (r *ReviewRepository) ListByUserID(userID uint) ([]model.Review, error) {
	var list []model.Review
	err := r.db.Where("user_id = ?", userID).Order("id desc").Find(&list).Error
	return list, err
}

func (r *ReviewRepository) GetAvgScore(courierID uint) (float64, error) {
	var avg float64
	err := r.db.Model(&model.Review{}).Where("courier_user_id = ?", courierID).Select("avg(score)").Scan(&avg).Error
	return avg, err
}
