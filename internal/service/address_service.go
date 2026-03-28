package service

import (
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
)

type AddressService struct {
	repo *repository.AddressRepository
}

func NewAddressService(repo *repository.AddressRepository) *AddressService {
	return &AddressService{repo: repo}
}

func (s *AddressService) Create(addr *model.Address) error {
	// 如果是第一个地址，设为默认
	count, _ := s.repo.CountByUserID(addr.UserID)
	if count == 0 {
		addr.IsDefault = true
	} else if addr.IsDefault {
		_ = s.repo.ResetDefault(addr.UserID)
	}
	return s.repo.Create(addr)
}

func (s *AddressService) List(uid uint) ([]model.Address, error) {
	return s.repo.ListByUserID(uid)
}

func (s *AddressService) Update(addr *model.Address) error {
	existing, err := s.repo.FindByID(addr.ID)
	if err != nil {
		return err
	}
	if existing.UserID != addr.UserID {
		return model.ErrForbidden
	}
	if addr.IsDefault {
		_ = s.repo.ResetDefault(addr.UserID)
	}
	// 更新字段
	existing.Tag = addr.Tag
	existing.Contact = addr.Contact
	existing.Phone = addr.Phone
	existing.Province = addr.Province
	existing.City = addr.City
	existing.Detail = addr.Detail
	existing.Latitude = addr.Latitude
	existing.Longitude = addr.Longitude
	existing.IsDefault = addr.IsDefault
	return s.repo.Update(existing)
}

func (s *AddressService) Delete(id, uid uint) error {
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if existing.UserID != uid {
		return model.ErrForbidden
	}
	return s.repo.Delete(id)
}

func (s *AddressService) SetDefault(id, uid uint) error {
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if existing.UserID != uid {
		return model.ErrForbidden
	}
	_ = s.repo.ResetDefault(uid)
	existing.IsDefault = true
	return s.repo.Update(existing)
}
