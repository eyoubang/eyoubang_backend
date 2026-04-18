package service

import (
	"errors"
	"errands-backend/internal/model"
	"errands-backend/internal/repository"

	"gorm.io/gorm"
)

type PortalService struct {
	userRepo    *repository.UserRepository
	orderRepo   *repository.OrderRepository
	riderRepo   *repository.RiderRepository
	paymentRepo *repository.PaymentRepository
	wallet      *WalletService
}

func NewPortalService(userRepo *repository.UserRepository, orderRepo *repository.OrderRepository, riderRepo *repository.RiderRepository, paymentRepo *repository.PaymentRepository, wallet *WalletService) *PortalService {
	return &PortalService{
		userRepo:    userRepo,
		orderRepo:   orderRepo,
		riderRepo:   riderRepo,
		paymentRepo: paymentRepo,
		wallet:      wallet,
	}
}

func (s *PortalService) Dashboard(userID uint) (map[string]interface{}, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	walletSummary, err := s.wallet.Summary(userID)
	if err != nil {
		return nil, err
	}

	publishedOrderCount, err := s.orderRepo.CountByUserID(userID)
	if err != nil {
		return nil, err
	}

	pendingPayment, err := s.paymentRepo.CountUnpaidByUserID(userID)
	if err != nil {
		return nil, err
	}
	pendingReview, err := s.orderRepo.CountPendingReviewByUserID(userID)
	if err != nil {
		return nil, err
	}

	var completedOrderCount int64
	var pendingAccept int64
	var inProgress int64
	var finished int64
	var courierProfile map[string]interface{}
	var realNameVerified bool
	var realNameVerifiedAt string

	cp, err := s.riderRepo.FindProfileByUserID(userID)
	switch {
	case err == nil:
		realNameVerified = true
		realNameVerifiedAt = cp.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
		completedOrderCount, err = s.orderRepo.CountByCourierIDAndStatuses(userID, model.OrderStatusFinished)
		if err != nil {
			return nil, err
		}
		pendingAccept, err = s.orderRepo.CountByCourierIDAndStatuses(userID, model.OrderStatusAssigned)
		if err != nil {
			return nil, err
		}
		inProgress, err = s.orderRepo.CountByCourierIDAndStatuses(userID, model.OrderStatusPickedUp, model.OrderStatusDelivered)
		if err != nil {
			return nil, err
		}
		finished = completedOrderCount
		courierProfile = map[string]interface{}{
			"verification_status": "approved",
			"level":               5,
			"badge_name":          "金牌跑腿",
			"online":              cp.Online,
		}
	case errors.Is(err, gorm.ErrRecordNotFound):
		completedOrderCount, err = s.orderRepo.CountByUserIDAndStatuses(userID, model.OrderStatusFinished)
		if err != nil {
			return nil, err
		}
		pendingAccept, err = s.orderRepo.CountByUserIDAndStatuses(userID, model.OrderStatusAssigned)
		if err != nil {
			return nil, err
		}
		inProgress, err = s.orderRepo.CountByUserIDAndStatuses(userID, model.OrderStatusPickedUp, model.OrderStatusDelivered)
		if err != nil {
			return nil, err
		}
		finished = completedOrderCount
	default:
		return nil, err
	}

	return map[string]interface{}{
		"user": map[string]interface{}{
			"id":                      user.ID,
			"display_id":              buildDisplayID(user.ID),
			"name":                    user.Name,
			"avatar_url":              user.AvatarURL,
			"role":                    user.Role,
			"real_name_verified":      realNameVerified,
			"real_name_verified_at":   realNameVerifiedAt,
			"theme_code":              "sky_blue",
			"published_order_count":   publishedOrderCount,
			"completed_order_count":   completedOrderCount,
			"credit_score":            user.Score,
			"rating_score":            user.Score,
			"pending_order_count":     pendingPayment,
			"accepted_order_count":    pendingAccept,
			"in_progress_order_count": inProgress,
			"finished_order_count":    finished,
			"pending_review_count":    pendingReview,
		},
		"wallet_summary": walletSummary,
		"order_tabs": map[string]int64{
			"pending_payment": pendingPayment,
			"pending_accept":  pendingAccept,
			"in_progress":     inProgress,
			"finished":        finished,
			"pending_review":  pendingReview,
		},
		"courier_profile": courierProfile,
		"preferences": map[string]interface{}{
			"theme_code": "sky_blue",
		},
		"invite_summary": map[string]interface{}{
			"invite_count": 0,
			"reward_fen":   0,
		},
	}, nil
}

func buildDisplayID(id uint) string {
	return "EB" + leftPadUint(id, 4)
}

func leftPadUint(id uint, width int) string {
	raw := "0000000000"
	value := raw + itoa(uint64(id))
	if len(value) < width {
		return value
	}
	return value[len(value)-width:]
}

func itoa(v uint64) string {
	if v == 0 {
		return "0"
	}
	buf := make([]byte, 0, 20)
	for v > 0 {
		buf = append([]byte{byte('0' + v%10)}, buf...)
		v /= 10
	}
	return string(buf)
}
