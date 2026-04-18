package repository

import (
	"errands-backend/internal/model"

	"gorm.io/gorm"
)

type WalletOperationRepository struct {
	db *gorm.DB
}

func NewWalletOperationRepository(db *gorm.DB) *WalletOperationRepository {
	return &WalletOperationRepository{db: db}
}

func (r *WalletOperationRepository) Create(operation *model.WalletOperation) error {
	return r.db.Create(operation).Error
}

func (r *WalletOperationRepository) FindByBizKey(bizKey string) (*model.WalletOperation, error) {
	var item model.WalletOperation
	err := r.db.Where("biz_key = ?", bizKey).First(&item).Error
	return &item, err
}

func (r *WalletOperationRepository) FindByIDAndUserID(id, userID uint) (*model.WalletOperation, error) {
	var item model.WalletOperation
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&item).Error
	return &item, err
}

func (r *WalletOperationRepository) ListByUserID(userID uint, opType string, page, size int) ([]model.WalletOperation, error) {
	tx := r.db.Where("user_id = ?", userID).Order("id desc")
	if opType != "" && opType != "all" {
		tx = tx.Where("type = ?", opType)
	}
	var list []model.WalletOperation
	err := tx.Offset((page - 1) * size).Limit(size).Find(&list).Error
	return list, err
}
