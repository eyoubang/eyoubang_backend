package model

import "time"

type Feedback struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"index" json:"user_id"`
	Type         string    `gorm:"size:32;index" json:"type"`
	Content      string    `gorm:"size:500" json:"content"`
	Contact      string    `gorm:"size:50" json:"contact"`
	Attachments  string    `gorm:"type:text" json:"attachments"`
	Status       string    `gorm:"size:32;index" json:"status"`
	SubmittedAt  time.Time `json:"submitted_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
