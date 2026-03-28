package service

import (
	"context"
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
)

type RiderService struct {
	repo *repository.RiderRepository
}

func NewRiderService(repo *repository.RiderRepository) *RiderService {
	return &RiderService{repo: repo}
}

func (s *RiderService) UpsertProfile(cp *model.CourierProfile) error {
	existing, err := s.repo.FindProfileByUserID(cp.UserID)
	if err == nil {
		cp.ID = existing.ID
		cp.Online = existing.Online // 保持在线状态不变
	}
	return s.repo.UpsertProfile(cp)
}

func (s *RiderService) GetProfile(uid uint) (*model.CourierProfile, error) {
	return s.repo.FindProfileByUserID(uid)
}

func (s *RiderService) SetOnline(uid uint, online bool) error {
	return s.repo.SetOnline(uid, online)
}

func (s *RiderService) ReportLocation(uid uint, lat, lng float64) error {
	return s.repo.UpdateLocation(context.Background(), uid, lat, lng)
}

func (s *RiderService) GetLocation(uid uint) (float64, float64, error) {
	return s.repo.GetLocation(context.Background(), uid)
}
