package model

import "time"

type ChatMessage struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	OrderID    uint      `gorm:"index" json:"order_id"`
	SenderID   uint      `gorm:"index" json:"sender_id"`
	ReceiverID uint      `gorm:"index" json:"receiver_id"`
	Content    string    `gorm:"size:1000" json:"content"`
	Read       bool      `gorm:"index" json:"read"`
	CreatedAt  time.Time `json:"created_at"`
}

type Notification struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	Type      string    `gorm:"size:32;index" json:"type"`
	BizType   string    `gorm:"size:32;index" json:"biz_type"`
	BizID     uint      `gorm:"index" json:"biz_id"`
	Title     string    `gorm:"size:120" json:"title"`
	Content   string    `gorm:"size:500" json:"content"`
	Icon      string    `gorm:"size:64" json:"icon"`
	ActionURL string    `gorm:"size:255" json:"action_url"`
	Read      bool      `gorm:"index" json:"read"`
	CreatedAt time.Time `json:"created_at"`
}
