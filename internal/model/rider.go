package model

import "time"

type CourierProfile struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"uniqueIndex" json:"user_id"`
	RealName    string    `gorm:"size:100" json:"real_name"`
	IDCard      string    `gorm:"size:64" json:"id_card"`
	Certificate string    `gorm:"size:255" json:"certificate"`
	Online      bool      `gorm:"index" json:"online"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
