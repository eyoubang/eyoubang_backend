package repository

import (
	"context"
	"errands-backend/internal/model"
	"strconv"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type RiderRepository struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewRiderRepository(db *gorm.DB, redis *redis.Client) *RiderRepository {
	return &RiderRepository{db: db, redis: redis}
}

func (r *RiderRepository) FindProfileByUserID(uid uint) (*model.CourierProfile, error) {
	var cp model.CourierProfile
	err := r.db.Where("user_id = ?", uid).First(&cp).Error
	return &cp, err
}

func (r *RiderRepository) UpsertProfile(cp *model.CourierProfile) error {
	if cp.ID == 0 {
		return r.db.Create(cp).Error
	}
	return r.db.Save(cp).Error
}

func (r *RiderRepository) SetOnline(uid uint, online bool) error {
	return r.db.Model(&model.CourierProfile{}).Where("user_id = ?", uid).Update("online", online).Error
}

func (r *RiderRepository) UpdateLocation(ctx context.Context, uid uint, lat, lng float64) error {
	return r.redis.GeoAdd(ctx, "courier:geo", &redis.GeoLocation{
		Name:      strconv.Itoa(int(uid)),
		Longitude: lng,
		Latitude:  lat,
	}).Err()
}

func (r *RiderRepository) GetLocation(ctx context.Context, uid uint) (float64, float64, error) {
	pos, err := r.redis.GeoPos(ctx, "courier:geo", strconv.Itoa(int(uid))).Result()
	if err != nil {
		return 0, 0, err
	}
	if len(pos) == 0 || pos[0] == nil {
		return 0, 0, redis.Nil
	}
	return pos[0].Latitude, pos[0].Longitude, nil
}

func (r *RiderRepository) FindOnlineRiders(ctx context.Context) ([]uint, error) {
	// 简单实现：从DB找在线的，或者从Redis找
	var riders []model.CourierProfile
	if err := r.db.Where("online = ?", true).Find(&riders).Error; err != nil {
		return nil, err
	}
	var ids []uint
	for _, r := range riders {
		ids = append(ids, r.UserID)
	}
	return ids, nil
}
