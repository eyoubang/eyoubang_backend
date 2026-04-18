package model

import "time"

const (
	WalletTransactionTypeIncome   = "income"
	WalletTransactionTypeExpense  = "expense"
	WalletTransactionTypeRecharge = "recharge"
	WalletTransactionTypeWithdraw = "withdraw"
)

const (
	WalletTransactionStatusSuccess = "success"
)

type WalletTransaction struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	UserID         uint      `gorm:"index" json:"user_id"`
	Type           string    `gorm:"size:32;index" json:"type"`
	Title          string    `gorm:"size:120" json:"title"`
	AmountFen      int64     `json:"amount_fen"`
	Direction      string    `gorm:"size:8" json:"direction"`
	Status         string    `gorm:"size:32;index" json:"status"`
	RelatedOrderID uint      `gorm:"index" json:"related_order_id"`
	BizKey         string    `gorm:"size:128;uniqueIndex" json:"biz_key"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
