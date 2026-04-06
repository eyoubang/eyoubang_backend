package service

import (
	"context"
	"errors"
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
	"strings"

	"gorm.io/gorm"
)

type RiderService struct {
	repo *repository.RiderRepository
}

func NewRiderService(repo *repository.RiderRepository) *RiderService {
	return &RiderService{repo: repo}
}

func (s *RiderService) UpsertProfile(cp *model.CourierProfile) error {
	cp.RealName = strings.TrimSpace(cp.RealName)
	cp.IDCard = strings.TrimSpace(cp.IDCard)
	cp.Certificate = strings.TrimSpace(cp.Certificate)
	if cp.RealName == "" || cp.IDCard == "" {
		return badRequestf("real_name and id_card are required")
	}
	if len(cp.RealName) > 100 || len(cp.IDCard) > 64 || len(cp.Certificate) > 255 {
		return badRequestf("courier profile fields are too long")
	}
	existing, err := s.repo.FindProfileByUserID(cp.UserID)
	if err == nil {
		cp.ID = existing.ID
		cp.Online = existing.Online
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return s.repo.UpsertProfile(cp)
}

func (s *RiderService) GetProfile(uid uint) (*model.CourierProfile, error) {
	return s.repo.FindProfileByUserID(uid)
}

func (s *RiderService) SetOnline(uid uint, online bool) error {
	if _, err := s.repo.FindProfileByUserID(uid); err != nil {
		return err
	}
	return s.repo.SetOnline(uid, online)
}

func (s *RiderService) ReportLocation(uid uint, lat, lng float64) error {
	if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return badRequestf("invalid latitude or longitude")
	}
	if _, err := s.repo.FindProfileByUserID(uid); err != nil {
		return err
	}
	return s.repo.UpdateLocation(context.Background(), uid, lat, lng)
}

func (s *RiderService) GetLocation(uid uint) (float64, float64, error) {
	return s.repo.GetLocation(context.Background(), uid)
}
