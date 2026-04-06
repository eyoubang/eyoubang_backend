package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PaymentService struct {
	repo      *repository.PaymentRepository
	orderRepo *repository.OrderRepository
	config    Config
}

func NewPaymentService(repo *repository.PaymentRepository, orderRepo *repository.OrderRepository, config Config) *PaymentService {
	return &PaymentService{repo: repo, orderRepo: orderRepo, config: config}
}

func (s *PaymentService) Create(orderID uint, amount int64) (*model.Payment, error) {
	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		return nil, err
	}
	if order.Status == model.OrderStatusCanceled || order.Status == model.OrderStatusFinished {
		return nil, fmt.Errorf("%w: order status does not allow payment", model.ErrConflict)
	}
	p := &model.Payment{
		OrderID:    orderID,
		AmountFen:  amount,
		Status:     model.PaymentStatusUnpaid,
		OutTradeNo: fmt.Sprintf("wx_%d_%d", orderID, time.Now().UnixNano()),
	}
	existing, err := s.repo.FindByOrderID(orderID)
	if err == nil {
		if existing.Status == model.PaymentStatusRefunded {
			return nil, fmt.Errorf("%w: order has already been refunded", model.ErrConflict)
		}
		return existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err := s.repo.Create(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *PaymentService) Get(orderID uint) (*model.Payment, error) {
	return s.repo.FindByOrderID(orderID)
}

func (s *PaymentService) HandleCallback(outTradeNo, txnID string, amount int64) error {
	p, err := s.repo.FindByOutTradeNo(outTradeNo)
	if err != nil {
		return err
	}
	if p.Status == model.PaymentStatusPaid {
		return nil
	}
	if p.AmountFen != amount {
		return badRequestf("amount mismatch")
	}
	now := time.Now()
	p.Status = model.PaymentStatusPaid
	p.WechatTxnID = txnID
	p.PaidAt = &now
	return s.repo.Update(p)
}

func (s *PaymentService) Refund(orderID uint) (*model.Payment, error) {
	p, err := s.repo.FindByOrderID(orderID)
	if err != nil {
		return nil, err
	}
	if p.Status == model.PaymentStatusRefunded {
		return p, nil
	}
	if p.Status != model.PaymentStatusPaid {
		return nil, fmt.Errorf("%w: payment is not paid", model.ErrConflict)
	}
	now := time.Now()
	p.Status = model.PaymentStatusRefunded
	p.RefundTxnID = fmt.Sprintf("refund_%d", now.UnixNano())
	p.RefundedAt = &now
	if err := s.repo.Update(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *PaymentService) VerifyCallbackSignature(outTradeNo, txnID string, amount int64, signature string) error {
	signature = strings.TrimSpace(signature)
	if signature == "" {
		return badRequestf("signature is required")
	}
	expected := s.SignCallback(outTradeNo, txnID, amount)
	if !hmac.Equal([]byte(expected), []byte(signature)) {
		return badRequestf("invalid callback signature")
	}
	return nil
}

func (s *PaymentService) SignCallback(outTradeNo, txnID string, amount int64) string {
	payload := fmt.Sprintf("%s:%s:%d", outTradeNo, txnID, amount)
	mac := hmac.New(sha256.New, []byte(s.config.PaymentCallbackSecret))
	_, _ = mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}
