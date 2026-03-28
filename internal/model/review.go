package model

import "time"

type Review struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	OrderID       uint      `gorm:"uniqueIndex" json:"order_id"`
	UserID        uint      `gorm:"index" json:"user_id"`
	CourierUserID uint      `gorm:"index" json:"courier_user_id"`
	Score         int       `json:"score"`
	Comment       string    `gorm:"size:500" json:"comment"`
	CreatedAt     time.Time `json:"created_at"`
}
