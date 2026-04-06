package service

import (
	"errors"
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

type ReviewService struct {
	repo      *repository.ReviewRepository
	orderRepo *repository.OrderRepository
	userRepo  *repository.UserRepository
}

func NewReviewService(repo *repository.ReviewRepository, orderRepo *repository.OrderRepository, userRepo *repository.UserRepository) *ReviewService {
	return &ReviewService{repo: repo, orderRepo: orderRepo, userRepo: userRepo}
}

func (s *ReviewService) Create(r *model.Review) error {
	r.Comment = strings.TrimSpace(r.Comment)
	if r.Score < 1 || r.Score > 5 {
		return badRequestf("score must be between 1 and 5")
	}
	if len(r.Comment) > 500 {
		return badRequestf("comment is too long")
	}
	order, err := s.orderRepo.FindByID(r.OrderID)
	if err != nil {
		return err
	}
	if order.UserID != r.UserID {
		return model.ErrForbidden
	}
	if order.CourierUserID == 0 {
		return badRequestf("order has no courier")
	}
	if order.Status != model.OrderStatusFinished && order.Status != model.OrderStatusDelivered {
		return badRequestf("order is not completed yet")
	}
	r.CourierUserID = order.CourierUserID
	if _, err := s.repo.FindByOrderID(r.OrderID); err == nil {
		return fmt.Errorf("%w: review already exists", model.ErrConflict)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if err := s.repo.Create(r); err != nil {
		return err
	}
	avg, err := s.repo.GetAvgScore(r.CourierUserID)
	if err != nil {
		return err
	}
	return s.userRepo.UpdateScore(r.CourierUserID, avg)
}

func (s *ReviewService) ListByCourier(courierID uint) ([]model.Review, error) {
	return s.repo.ListByCourierID(courierID)
}

func (s *ReviewService) ListByUser(userID uint) ([]model.Review, error) {
	return s.repo.ListByUserID(userID)
}
