package repository

import (
	"errors"
	"errands-backend/internal/model"
	"strings"

	"gorm.io/gorm"
)

type WalletRepository struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) *WalletRepository {
	return &WalletRepository{db: db}
}

func (r *WalletRepository) Create(txn *model.WalletTransaction) error {
	return r.db.Create(txn).Error
}

func (r *WalletRepository) FindByBizKey(bizKey string) (*model.WalletTransaction, error) {
	var txn model.WalletTransaction
	err := r.db.Where("biz_key = ?", bizKey).First(&txn).Error
	return &txn, err
}

func (r *WalletRepository) FindByID(id uint) (*model.WalletTransaction, error) {
	var txn model.WalletTransaction
	err := r.db.First(&txn, id).Error
	return &txn, err
}

func (r *WalletRepository) CreateIfAbsent(txn *model.WalletTransaction) error {
	if txn.BizKey == "" {
		return r.Create(txn)
	}
	_, err := r.FindByBizKey(txn.BizKey)
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return r.Create(txn)
}

func (r *WalletRepository) ListByUserID(userID uint, txnType string, page, size int) ([]model.WalletTransaction, error) {
	tx := r.db.Where("user_id = ?", userID).Order("id desc")
	txnType = strings.TrimSpace(txnType)
	if txnType != "" && txnType != "all" {
		tx = tx.Where("type = ?", txnType)
	}
	var list []model.WalletTransaction
	err := tx.Offset((page - 1) * size).Limit(size).Find(&list).Error
	return list, err
}

func (r *WalletRepository) SumAmountByUserIDAndTypes(userID uint, types ...string) (int64, error) {
	tx := r.db.Model(&model.WalletTransaction{}).Where("user_id = ? AND status = ?", userID, model.WalletTransactionStatusSuccess)
	if len(types) > 0 {
		tx = tx.Where("type IN ?", types)
	}
	var total int64
	err := tx.Select("COALESCE(SUM(amount_fen), 0)").Scan(&total).Error
	return total, err
}
