package model

import "time"

type Address struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	Tag       string    `gorm:"size:30" json:"tag"`
	Contact   string    `gorm:"size:100" json:"contact"`
	Phone     string    `gorm:"size:20" json:"phone"`
	Province  string    `gorm:"size:50" json:"province"`
	City      string    `gorm:"size:50" json:"city"`
	Detail    string    `gorm:"size:255" json:"detail"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	IsDefault bool      `gorm:"index" json:"is_default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
