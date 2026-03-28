package model

import "time"

const (
	PaymentStatusUnpaid   = "unpaid"
	PaymentStatusPaid     = "paid"
	PaymentStatusRefunded = "refunded"
)

type Payment struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	OrderID     uint      `gorm:"uniqueIndex" json:"order_id"`
	OutTradeNo  string    `gorm:"size:64;uniqueIndex" json:"out_trade_no"`
	AmountFen   int64     `json:"amount_fen"`
	Status      string    `gorm:"size:32;index" json:"status"`
	WechatTxnID string    `gorm:"size:64" json:"wechat_txn_id"`
	RefundTxnID string    `gorm:"size:64" json:"refund_txn_id"`
	PaidAt      *time.Time
	RefundedAt  *time.Time
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
