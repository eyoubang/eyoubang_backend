package model

import "time"

const (
	WalletOperationTypeRecharge = "recharge"
	WalletOperationTypeWithdraw = "withdraw"
)

const (
	WalletOperationStatusSuccess = "success"
)

type WalletOperation struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	UserID         uint      `gorm:"index" json:"user_id"`
	BizNo          string    `gorm:"size:64;uniqueIndex" json:"biz_no"`
	BizKey         string    `gorm:"size:128;uniqueIndex" json:"biz_key"`
	Type           string    `gorm:"size:32;index" json:"type"`
	AmountFen      int64     `json:"amount_fen"`
	Status         string    `gorm:"size:32;index" json:"status"`
	Channel        string    `gorm:"size:32" json:"channel"`
	TransactionID  uint      `gorm:"index" json:"transaction_id"`
	CompletedAt    time.Time `json:"completed_at"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
