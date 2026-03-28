package service

import (
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
)

type ReviewService struct {
	repo *repository.ReviewRepository
}

func NewReviewService(repo *repository.ReviewRepository) *ReviewService {
	return &ReviewService{repo: repo}
}

func (s *ReviewService) Create(r *model.Review) error {
	// 检查是否已评价（略，Repo层或这里可以加校验）
	return s.repo.Create(r)
}

func (s *ReviewService) ListByCourier(courierID uint) ([]model.Review, error) {
	return s.repo.ListByCourierID(courierID)
}

func (s *ReviewService) ListByUser(userID uint) ([]model.Review, error) {
	return s.repo.ListByUserID(userID)
}
