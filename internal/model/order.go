package model

import "time"

const (
	OrderStatusPending   = "pending"
	OrderStatusAssigned  = "assigned"
	OrderStatusPickedUp  = "picked_up"
	OrderStatusDelivered = "delivered"
	OrderStatusFinished  = "finished"
	OrderStatusCanceled  = "canceled"
)

type Order struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	UserID             uint      `gorm:"index" json:"user_id"`
	CourierUserID      uint      `gorm:"index" json:"courier_user_id"`
	ServiceType        string    `gorm:"size:32;index" json:"service_type"`
	PickupAddress      string    `gorm:"size:255" json:"pickup_address"`
	PickupLat          float64   `json:"pickup_lat"`
	PickupLng          float64   `json:"pickup_lng"`
	DropoffAddress     string    `gorm:"size:255" json:"dropoff_address"`
	DropoffLat         float64   `json:"dropoff_lat"`
	DropoffLng         float64   `json:"dropoff_lng"`
	PickupCode         string    `gorm:"size:64" json:"pickup_code"`
	GoodsDesc          string    `gorm:"size:255" json:"goods_desc"`
	Remark             string    `gorm:"size:255" json:"remark"`
	Attachments        string    `gorm:"type:text" json:"attachments"`
	AmountFen          int64     `json:"amount_fen"`
	RewardOption       string    `gorm:"size:32" json:"reward_option"`
	IsUrgent           bool      `gorm:"index" json:"is_urgent"`
	Status             string    `gorm:"size:32;index" json:"status"`
	DistanceMeter      float64   `json:"distance_meter"`
	ExpectedFinishedAt time.Time `json:"expected_finished_at"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type OrderEvent struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	OrderID      uint      `gorm:"index" json:"order_id"`
	FromStatus   string    `gorm:"size:32" json:"from_status"`
	ToStatus     string    `gorm:"size:32;index" json:"to_status"`
	OperatorID   uint      `gorm:"index" json:"operator_id"`
	OperatorRole string    `gorm:"size:20" json:"operator_role"`
	Note         string    `gorm:"size:255" json:"note"`
	CreatedAt    time.Time `json:"created_at"`
}
