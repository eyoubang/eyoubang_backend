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
	repo       *repository.PaymentRepository
	orderRepo  *repository.OrderRepository
	walletRepo *repository.WalletRepository
	messageRepo *repository.MessageRepository
	config     Config
}

func NewPaymentService(repo *repository.PaymentRepository, orderRepo *repository.OrderRepository, walletRepo *repository.WalletRepository, messageRepo *repository.MessageRepository, config Config) *PaymentService {
	return &PaymentService{repo: repo, orderRepo: orderRepo, walletRepo: walletRepo, messageRepo: messageRepo, config: config}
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
	if err := s.repo.Update(p); err != nil {
		return err
	}
	order, err := s.orderRepo.FindByID(p.OrderID)
	if err != nil {
		return err
	}
	if err := s.walletRepo.CreateIfAbsent(&model.WalletTransaction{
		UserID:         order.UserID,
		Type:           model.WalletTransactionTypeExpense,
		Title:          "订单支付",
		AmountFen:      amount,
		Direction:      "out",
		Status:         model.WalletTransactionStatusSuccess,
		RelatedOrderID: order.ID,
		BizKey:         "payment:paid:" + outTradeNo,
	}); err != nil {
		return err
	}
	return s.messageRepo.CreateNotification(&model.Notification{
		UserID:    order.UserID,
		Type:      "order",
		BizType:   "order",
		BizID:     order.ID,
		Title:     "支付成功",
		Content:   "订单支付成功，等待跑腿员接单。",
		Icon:      "payment",
		ActionURL: "/pages/order/detail?id=" + fmt.Sprintf("%d", order.ID),
	})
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
	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		return nil, err
	}
	if err := s.walletRepo.CreateIfAbsent(&model.WalletTransaction{
		UserID:         order.UserID,
		Type:           model.WalletTransactionTypeIncome,
		Title:          "订单退款",
		AmountFen:      p.AmountFen,
		Direction:      "in",
		Status:         model.WalletTransactionStatusSuccess,
		RelatedOrderID: order.ID,
		BizKey:         "payment:refund:" + p.RefundTxnID,
	}); err != nil {
		return nil, err
	}
	if err := s.messageRepo.CreateNotification(&model.Notification{
		UserID:    order.UserID,
		Type:      "order",
		BizType:   "order",
		BizID:     order.ID,
		Title:     "退款成功",
		Content:   "订单已退款，金额已退回钱包流水。",
		Icon:      "refund",
		ActionURL: "/pages/order/detail?id=" + fmt.Sprintf("%d", order.ID),
	}); err != nil {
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
