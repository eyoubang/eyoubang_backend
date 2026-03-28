package repository

import (
	"errands-backend/internal/model"

	"gorm.io/gorm"
)

type AddressRepository struct {
	db *gorm.DB
}

func NewAddressRepository(db *gorm.DB) *AddressRepository {
	return &AddressRepository{db: db}
}

func (r *AddressRepository) Create(addr *model.Address) error {
	return r.db.Create(addr).Error
}

func (r *AddressRepository) ListByUserID(uid uint) ([]model.Address, error) {
	var list []model.Address
	err := r.db.Where("user_id = ?", uid).Order("id desc").Find(&list).Error
	return list, err
}

func (r *AddressRepository) FindByID(id uint) (*model.Address, error) {
	var addr model.Address
	err := r.db.First(&addr, id).Error
	return &addr, err
}

func (r *AddressRepository) Update(addr *model.Address) error {
	return r.db.Save(addr).Error
}

func (r *AddressRepository) Delete(id uint) error {
	return r.db.Delete(&model.Address{}, id).Error
}

func (r *AddressRepository) CountByUserID(uid uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.Address{}).Where("user_id = ?", uid).Count(&count).Error
	return count, err
}

func (r *AddressRepository) ResetDefault(uid uint) error {
	return r.db.Model(&model.Address{}).Where("user_id = ?", uid).Update("is_default", false).Error
}
