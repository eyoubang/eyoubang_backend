package service

import (
	"context"
	"errands-backend/internal/infra"
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
	"fmt"
)

type MessageService struct {
	repo      *repository.MessageRepository
	orderRepo *repository.OrderRepository
	publisher infra.Publisher
}

func NewMessageService(repo *repository.MessageRepository, orderRepo *repository.OrderRepository, publisher infra.Publisher) *MessageService {
	return &MessageService{repo: repo, orderRepo: orderRepo, publisher: publisher}
}

// Chat Methods

func (s *MessageService) SaveChatMessage(msg *model.ChatMessage) error {
	return s.repo.CreateChatMessage(msg)
}

func (s *MessageService) ChatHistory(orderID, uid uint, role string) ([]model.ChatMessage, error) {
	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		return nil, err
	}
	if err := ensureOrderAccess(order, uid, role); err != nil {
		return nil, err
	}
	return s.repo.ListChatHistory(orderID)
}

func (s *MessageService) UnreadChatCount(uid uint) (int64, error) {
	return s.repo.CountUnreadChat(uid)
}

// Notification Methods

func (s *MessageService) CreateNotification(userID uint, title, content string) error {
	n := &model.Notification{UserID: userID, Title: title, Content: content}
	if err := s.repo.CreateNotification(n); err != nil {
		return err
	}
	payload := []byte(fmt.Sprintf(`{"user_id":%d,"title":"%s"}`, userID, title))
	if s.publisher != nil {
		return s.publisher.Publish(context.Background(), "notification", payload)
	}
	return nil
}

func (s *MessageService) ListNotifications(uid uint, page, size int) ([]model.Notification, error) {
	return s.repo.ListNotifications(uid, page, size)
}

func (s *MessageService) UnreadNotificationCount(uid uint) (int64, error) {
	return s.repo.CountUnreadNotifications(uid)
}

func (s *MessageService) ReadNotification(id, uid uint) error {
	return s.repo.MarkNotificationRead(id, uid)
}

func (s *MessageService) ReadAllNotifications(uid uint) error {
	return s.repo.MarkAllNotificationsRead(uid)
}
