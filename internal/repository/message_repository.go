package repository

import (
	"errands-backend/internal/model"

	"gorm.io/gorm"
)

type MessageRepository struct {
	db *gorm.DB
}

func NewMessageRepository(db *gorm.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

func (r *MessageRepository) CreateChatMessage(msg *model.ChatMessage) error {
	return r.db.Create(msg).Error
}

func (r *MessageRepository) ListChatHistory(orderID uint) ([]model.ChatMessage, error) {
	var list []model.ChatMessage
	err := r.db.Where("order_id = ?", orderID).Order("id asc").Find(&list).Error
	return list, err
}

func (r *MessageRepository) CountUnreadChat(uid uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.ChatMessage{}).Where("receiver_id = ? AND `read` = ?", uid, false).Count(&count).Error
	return count, err
}

func (r *MessageRepository) CreateNotification(n *model.Notification) error {
	return r.db.Create(n).Error
}

func (r *MessageRepository) FindNotificationByID(id, uid uint) (*model.Notification, error) {
	var item model.Notification
	err := r.db.Where("id = ? AND user_id = ?", id, uid).First(&item).Error
	return &item, err
}

func (r *MessageRepository) ListNotifications(uid uint, notificationType string, page, size int) ([]model.Notification, error) {
	var list []model.Notification
	tx := r.db.Where("user_id = ?", uid).Order("id desc")
	if notificationType != "" && notificationType != "all" {
		tx = tx.Where("type = ?", notificationType)
	}
	err := tx.Offset((page - 1) * size).Limit(size).Find(&list).Error
	return list, err
}

func (r *MessageRepository) CountUnreadNotificationsByType(uid uint, types ...string) (int64, error) {
	var count int64
	tx := r.db.Model(&model.Notification{}).Where("user_id = ? AND `read` = ?", uid, false)
	if len(types) > 0 {
		tx = tx.Where("type IN ?", types)
	}
	err := tx.Count(&count).Error
	return count, err
}

func (r *MessageRepository) CountUnreadChatByOrder(uid, orderID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.ChatMessage{}).
		Where("receiver_id = ? AND order_id = ? AND `read` = ?", uid, orderID, false).
		Count(&count).Error
	return count, err
}

func (r *MessageRepository) MarkChatReadByOrder(uid, orderID uint) (int64, error) {
	tx := r.db.Model(&model.ChatMessage{}).
		Where("receiver_id = ? AND order_id = ? AND `read` = ?", uid, orderID, false).
		Update("read", true)
	return tx.RowsAffected, tx.Error
}

func (r *MessageRepository) ListRecentChats(uid uint, limit int) ([]model.ChatMessage, error) {
	var list []model.ChatMessage
	err := r.db.Where("sender_id = ? OR receiver_id = ?", uid, uid).Order("id desc").Limit(limit).Find(&list).Error
	return list, err
}

func (r *MessageRepository) ListRecentNotificationsByType(uid uint, notificationType string, limit int) ([]model.Notification, error) {
	tx := r.db.Where("user_id = ?", uid).Order("id desc")
	if notificationType != "" && notificationType != "all" {
		tx = tx.Where("type = ?", notificationType)
	}
	var list []model.Notification
	err := tx.Limit(limit).Find(&list).Error
	return list, err
}

func (r *MessageRepository) CountUnreadNotifications(uid uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.Notification{}).Where("user_id = ? AND `read` = ?", uid, false).Count(&count).Error
	return count, err
}

func (r *MessageRepository) MarkNotificationRead(id, uid uint) error {
	tx := r.db.Model(&model.Notification{}).Where("id = ? AND user_id = ?", id, uid).Update("read", true)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *MessageRepository) MarkAllNotificationsRead(uid uint) error {
	return r.db.Model(&model.Notification{}).Where("user_id = ? AND `read` = ?", uid, false).Update("read", true).Error
}
