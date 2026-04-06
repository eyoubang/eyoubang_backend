package service

import (
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
	"strings"
)

type AddressService struct {
	repo *repository.AddressRepository
}

func NewAddressService(repo *repository.AddressRepository) *AddressService {
	return &AddressService{repo: repo}
}

func (s *AddressService) Create(addr *model.Address) error {
	if err := validateAddress(addr); err != nil {
		return err
	}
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
	if err := validateAddress(addr); err != nil {
		return err
	}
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
	if err := s.repo.Delete(id); err != nil {
		return err
	}
	if existing.IsDefault {
		list, err := s.repo.ListByUserID(uid)
		if err != nil {
			return err
		}
		if len(list) > 0 {
			next := list[0]
			next.IsDefault = true
			if err := s.repo.Update(&next); err != nil {
				return err
			}
		}
	}
	return nil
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

func validateAddress(addr *model.Address) error {
	addr.Tag = strings.TrimSpace(addr.Tag)
	addr.Contact = strings.TrimSpace(addr.Contact)
	addr.Phone = strings.TrimSpace(addr.Phone)
	addr.Province = strings.TrimSpace(addr.Province)
	addr.City = strings.TrimSpace(addr.City)
	addr.Detail = strings.TrimSpace(addr.Detail)
	if addr.Contact == "" || addr.Phone == "" || addr.Detail == "" || addr.City == "" || addr.Province == "" {
		return badRequestf("contact, phone, province, city and detail are required")
	}
	if len(addr.Tag) > 30 || len(addr.Contact) > 100 || len(addr.Phone) > 20 || len(addr.Province) > 50 || len(addr.City) > 50 || len(addr.Detail) > 255 {
		return badRequestf("address fields are too long")
	}
	if addr.Latitude < -90 || addr.Latitude > 90 || addr.Longitude < -180 || addr.Longitude > 180 {
		return badRequestf("invalid latitude or longitude")
	}
	return nil
}
