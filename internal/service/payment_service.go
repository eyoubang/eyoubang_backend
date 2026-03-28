package service

import (
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
	"fmt"
	"time"
)

type PaymentService struct {
	repo   *repository.PaymentRepository
	config Config
}

func NewPaymentService(repo *repository.PaymentRepository, config Config) *PaymentService {
	return &PaymentService{repo: repo, config: config}
}

func (s *PaymentService) Create(orderID uint, amount int64) (*model.Payment, error) {
	p := &model.Payment{
		OrderID:    orderID,
		AmountFen:  amount,
		Status:     model.PaymentStatusUnpaid,
		OutTradeNo: fmt.Sprintf("wx_%d_%d", orderID, time.Now().UnixNano()),
	}
	// Check if exists
	existing, err := s.repo.FindByOrderID(orderID)
	if err == nil {
		return existing, nil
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
		return fmt.Errorf("amount mismatch")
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
	if p.Status != model.PaymentStatusPaid {
		return nil, fmt.Errorf("not paid")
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
