package model

import "time"

const (
	RoleUser    = "user"
	RoleCourier = "courier"
)

type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Phone     string    `gorm:"size:20;uniqueIndex" json:"phone"`
	Password  string    `gorm:"size:255" json:"-"`
	Name      string    `gorm:"size:100" json:"name"`
	AvatarURL string    `gorm:"size:255" json:"avatar_url"`
	Role      string    `gorm:"size:20;index" json:"role"`
	Score     float64   `gorm:"default:5" json:"score"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
