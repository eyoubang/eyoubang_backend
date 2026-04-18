package repository

import (
	"context"
	"errands-backend/internal/model"
	"strings"
	"time"
	"strconv"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type OrderRepository struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewOrderRepository(db *gorm.DB, redis *redis.Client) *OrderRepository {
	return &OrderRepository{db: db, redis: redis}
}

func (r *OrderRepository) Create(order *model.Order) error {
	return r.db.Create(order).Error
}

func (r *OrderRepository) SavePickupLocation(ctx context.Context, orderID uint, lat, lng float64) error {
	if r.redis == nil {
		return nil
	}
	return r.redis.GeoAdd(ctx, "order:pickup:geo", &redis.GeoLocation{
		Name:      strconv.Itoa(int(orderID)),
		Longitude: lng,
		Latitude:  lat,
	}).Err()
}

func (r *OrderRepository) RemovePickupLocation(ctx context.Context, orderID uint) error {
	if r.redis == nil {
		return nil
	}
	return r.redis.ZRem(ctx, "order:pickup:geo", strconv.Itoa(int(orderID))).Err()
}

func (r *OrderRepository) FindByID(id uint) (*model.Order, error) {
	var order model.Order
	err := r.db.First(&order, id).Error
	return &order, err
}

func (r *OrderRepository) Update(order *model.Order) error {
	return r.db.Save(order).Error
}

func (r *OrderRepository) ListByUserID(uid uint, role string, status string, page, size int) ([]model.Order, error) {
	tx := r.db.Model(&model.Order{}).Order("id desc")
	if role == model.RoleUser {
		tx = tx.Where("user_id = ?", uid)
	} else if role == model.RoleCourier {
		tx = tx.Where("courier_user_id = ?", uid)
	}
	if status != "" {
		tx = tx.Where("status = ?", status)
	}
	var list []model.Order
	err := tx.Offset((page - 1) * size).Limit(size).Find(&list).Error
	return list, err
}

func (r *OrderRepository) ListByFilters(uid uint, role, status, serviceType string, urgentOnly bool, page, size int) ([]model.Order, error) {
	tx := r.db.Model(&model.Order{}).Order("id desc")
	switch role {
	case model.RoleUser:
		tx = tx.Where("user_id = ?", uid)
	case model.RoleCourier:
		tx = tx.Where("courier_user_id = ?", uid)
	}
	if status = strings.TrimSpace(status); status != "" {
		tx = tx.Where("status = ?", status)
	}
	if serviceType = strings.TrimSpace(serviceType); serviceType != "" {
		tx = tx.Where("service_type = ?", serviceType)
	}
	if urgentOnly {
		tx = tx.Where("is_urgent = ?", true)
	}
	var list []model.Order
	err := tx.Offset((page - 1) * size).Limit(size).Find(&list).Error
	return list, err
}

func (r *OrderRepository) ListDiscoverable(serviceType string, urgentOnly bool, limit int) ([]model.Order, error) {
	tx := r.db.Model(&model.Order{}).
		Where("status = ?", model.OrderStatusPending).
		Where("courier_user_id = ?", 0).
		Order("id desc")
	if serviceType = strings.TrimSpace(serviceType); serviceType != "" {
		tx = tx.Where("service_type = ?", serviceType)
	}
	if urgentOnly {
		tx = tx.Where("is_urgent = ?", true)
	}
	var list []model.Order
	err := tx.Limit(limit).Find(&list).Error
	return list, err
}

func (r *OrderRepository) ListNearbyDiscoverable(ctx context.Context, lat, lng, radiusMeter float64, serviceType string, urgentOnly bool, limit int) ([]model.Order, error) {
	if r.redis == nil || (lat == 0 && lng == 0) {
		return r.ListDiscoverable(serviceType, urgentOnly, limit)
	}
	results, err := r.redis.GeoRadius(ctx, "order:pickup:geo", lng, lat, &redis.GeoRadiusQuery{
		Radius:    radiusMeter,
		Unit:      "m",
		Count:     limit,
		Sort:      "ASC",
		WithCoord: true,
	}).Result()
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return []model.Order{}, nil
	}
	ids := make([]uint, 0, len(results))
	for _, item := range results {
		id, convErr := strconv.Atoi(item.Name)
		if convErr != nil || id <= 0 {
			continue
		}
		ids = append(ids, uint(id))
	}
	if len(ids) == 0 {
		return []model.Order{}, nil
	}
	tx := r.db.Model(&model.Order{}).
		Where("id IN ?", ids).
		Where("status = ?", model.OrderStatusPending).
		Where("courier_user_id = ?", 0)
	if serviceType = strings.TrimSpace(serviceType); serviceType != "" {
		tx = tx.Where("service_type = ?", serviceType)
	}
	if urgentOnly {
		tx = tx.Where("is_urgent = ?", true)
	}
	var list []model.Order
	if err := tx.Find(&list).Error; err != nil {
		return nil, err
	}
	orderMap := make(map[uint]model.Order, len(list))
	for _, item := range list {
		orderMap[item.ID] = item
	}
	ordered := make([]model.Order, 0, len(list))
	for _, id := range ids {
		if item, ok := orderMap[id]; ok {
			ordered = append(ordered, item)
		}
	}
	return ordered, nil
}

func (r *OrderRepository) CreateEvent(event *model.OrderEvent) error {
	return r.db.Create(event).Error
}

func (r *OrderRepository) ListEvents(orderID uint) ([]model.OrderEvent, error) {
	var list []model.OrderEvent
	err := r.db.Where("order_id = ?", orderID).Order("id asc").Find(&list).Error
	return list, err
}

func (r *OrderRepository) FindPendingOrders() ([]model.Order, error) {
	var list []model.Order
	err := r.db.Where("status = ?", model.OrderStatusPending).Find(&list).Error
	return list, err
}

func (r *OrderRepository) CountByUserID(uid uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.Order{}).Where("user_id = ?", uid).Count(&count).Error
	return count, err
}

func (r *OrderRepository) CountByUserIDAndStatuses(uid uint, statuses ...string) (int64, error) {
	var count int64
	tx := r.db.Model(&model.Order{}).Where("user_id = ?", uid)
	if len(statuses) > 0 {
		tx = tx.Where("status IN ?", statuses)
	}
	err := tx.Count(&count).Error
	return count, err
}

func (r *OrderRepository) CountByCourierIDAndStatuses(uid uint, statuses ...string) (int64, error) {
	var count int64
	tx := r.db.Model(&model.Order{}).Where("courier_user_id = ?", uid)
	if len(statuses) > 0 {
		tx = tx.Where("status IN ?", statuses)
	}
	err := tx.Count(&count).Error
	return count, err
}

func (r *OrderRepository) CountPendingReviewByUserID(uid uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.Order{}).
		Joins("LEFT JOIN reviews ON reviews.order_id = orders.id").
		Where("orders.user_id = ?", uid).
		Where("orders.status IN ?", []string{model.OrderStatusDelivered, model.OrderStatusFinished}).
		Where("reviews.id IS NULL").
		Count(&count).Error
	return count, err
}

type CourierDailyStat struct {
	Day       string
	OrderCount int64
	IncomeFen int64
}

type CourierMonthlyStat struct {
	Month      string
	OrderCount int64
	IncomeFen  int64
}

func (r *OrderRepository) CountByCourierIDWithin(uid uint, from, to time.Time, statuses ...string) (int64, error) {
	var count int64
	tx := r.db.Model(&model.Order{}).Where("courier_user_id = ?", uid).Where("created_at >= ? AND created_at < ?", from, to)
	if len(statuses) > 0 {
		tx = tx.Where("status IN ?", statuses)
	}
	err := tx.Count(&count).Error
	return count, err
}

func (r *OrderRepository) SumAmountByCourierIDWithin(uid uint, from, to time.Time, statuses ...string) (int64, error) {
	tx := r.db.Model(&model.Order{}).Where("courier_user_id = ?", uid).Where("created_at >= ? AND created_at < ?", from, to)
	if len(statuses) > 0 {
		tx = tx.Where("status IN ?", statuses)
	}
	var total int64
	err := tx.Select("COALESCE(SUM(amount_fen), 0)").Scan(&total).Error
	return total, err
}

func (r *OrderRepository) SumAmountByCourierID(uid uint, statuses ...string) (int64, error) {
	tx := r.db.Model(&model.Order{}).Where("courier_user_id = ?", uid)
	if len(statuses) > 0 {
		tx = tx.Where("status IN ?", statuses)
	}
	var total int64
	err := tx.Select("COALESCE(SUM(amount_fen), 0)").Scan(&total).Error
	return total, err
}

func (r *OrderRepository) CountByCourierID(uid uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.Order{}).Where("courier_user_id = ?", uid).Count(&count).Error
	return count, err
}

func (r *OrderRepository) DailyStatsByCourierID(uid uint, from time.Time, statuses ...string) ([]CourierDailyStat, error) {
	tx := r.db.Model(&model.Order{}).
		Select("DATE(created_at) as day, COUNT(*) as order_count, COALESCE(SUM(amount_fen), 0) as income_fen").
		Where("courier_user_id = ?", uid).
		Where("created_at >= ?", from)
	if len(statuses) > 0 {
		tx = tx.Where("status IN ?", statuses)
	}
	var list []CourierDailyStat
	err := tx.Group("DATE(created_at)").Order("day asc").Scan(&list).Error
	return list, err
}

func (r *OrderRepository) MonthlyStatsByCourierID(uid uint, limit int, statuses ...string) ([]CourierMonthlyStat, error) {
	tx := r.db.Model(&model.Order{}).
		Select("DATE_FORMAT(created_at, '%Y-%m') as month, COUNT(*) as order_count, COALESCE(SUM(amount_fen), 0) as income_fen").
		Where("courier_user_id = ?", uid)
	if len(statuses) > 0 {
		tx = tx.Where("status IN ?", statuses)
	}
	var list []CourierMonthlyStat
	err := tx.Group("DATE_FORMAT(created_at, '%Y-%m')").Order("month desc").Limit(limit).Scan(&list).Error
	return list, err
}
