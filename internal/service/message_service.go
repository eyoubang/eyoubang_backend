package service

import (
	"context"
	"errands-backend/internal/infra"
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
	"fmt"
	"sort"
	"strings"
	"time"
)

type MessageService struct {
	repo      *repository.MessageRepository
	orderRepo *repository.OrderRepository
	userRepo  *repository.UserRepository
	publisher infra.Publisher
}

func NewMessageService(repo *repository.MessageRepository, orderRepo *repository.OrderRepository, userRepo *repository.UserRepository, publisher infra.Publisher) *MessageService {
	return &MessageService{repo: repo, orderRepo: orderRepo, userRepo: userRepo, publisher: publisher}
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
	n := &model.Notification{
		UserID:    userID,
		Type:      "system",
		BizType:   "system",
		Title:     title,
		Content:   content,
		Icon:      "notice",
		ActionURL: "/pages/message/index",
	}
	if err := s.repo.CreateNotification(n); err != nil {
		return err
	}
	payload := []byte(fmt.Sprintf(`{"user_id":%d,"title":"%s"}`, userID, title))
	if s.publisher != nil {
		return s.publisher.Publish(context.Background(), "notification", payload)
	}
	return nil
}

func (s *MessageService) ListNotifications(uid uint, notificationType string, page, size int) ([]map[string]interface{}, error) {
	list, err := s.repo.ListNotifications(uid, notificationType, page, size)
	if err != nil {
		return nil, err
	}
	return decorateNotifications(list), nil
}

func (s *MessageService) NotificationDetail(uid, id uint) (map[string]interface{}, error) {
	item, err := s.repo.FindNotificationByID(id, uid)
	if err != nil {
		return nil, err
	}
	list := decorateNotifications([]model.Notification{*item})
	result := list[0]
	result["detail"] = item.Content
	result["can_jump"] = strings.TrimSpace(item.ActionURL) != ""
	return result, nil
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

func (s *MessageService) ReadChat(uid, orderID uint, role string) (map[string]interface{}, error) {
	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		return nil, err
	}
	if err := ensureOrderAccess(order, uid, role); err != nil {
		return nil, err
	}
	before, err := s.repo.CountUnreadChatByOrder(uid, orderID)
	if err != nil {
		return nil, err
	}
	affected, err := s.repo.MarkChatReadByOrder(uid, orderID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"order_id":     orderID,
		"read_count":   affected,
		"before_count": before,
		"after_count":  0,
	}, nil
}

func (s *MessageService) Overview(uid uint) (map[string]int64, error) {
	systemCount, err := s.repo.CountUnreadNotificationsByType(uid, "", "system")
	if err != nil {
		return nil, err
	}
	orderCount, err := s.repo.CountUnreadNotificationsByType(uid, "order")
	if err != nil {
		return nil, err
	}
	promoCount, err := s.repo.CountUnreadNotificationsByType(uid, "promo")
	if err != nil {
		return nil, err
	}
	chatCount, err := s.repo.CountUnreadChat(uid)
	if err != nil {
		return nil, err
	}
	return map[string]int64{
		"system_unread_count": systemCount,
		"order_unread_count":  orderCount,
		"promo_unread_count":  promoCount,
		"chat_unread_count":   chatCount,
	}, nil
}

func (s *MessageService) OverviewDetail(uid uint) (map[string]interface{}, error) {
	overview, err := s.Overview(uid)
	if err != nil {
		return nil, err
	}
	systemList, err := s.repo.ListRecentNotificationsByType(uid, "system", 3)
	if err != nil {
		return nil, err
	}
	orderList, err := s.repo.ListRecentNotificationsByType(uid, "order", 3)
	if err != nil {
		return nil, err
	}
	promoList, err := s.repo.ListRecentNotificationsByType(uid, "promo", 3)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"total_unread_count": overview["system_unread_count"] + overview["order_unread_count"] + overview["promo_unread_count"] + overview["chat_unread_count"],
		"cards": []map[string]interface{}{
			{
				"type":         "system",
				"title":        "系统通知",
				"unread_count": overview["system_unread_count"],
				"action_url":   "/pages/message/list?type=system",
				"latest":       firstNotification(decorateNotifications(systemList)),
			},
			{
				"type":         "order",
				"title":        "订单通知",
				"unread_count": overview["order_unread_count"],
				"action_url":   "/pages/message/list?type=order",
				"latest":       firstNotification(decorateNotifications(orderList)),
			},
			{
				"type":         "promo",
				"title":        "活动通知",
				"unread_count": overview["promo_unread_count"],
				"action_url":   "/pages/message/list?type=promo",
				"latest":       firstNotification(decorateNotifications(promoList)),
			},
			{
				"type":         "chat",
				"title":        "聊天消息",
				"unread_count": overview["chat_unread_count"],
				"action_url":   "/pages/message/chat",
			},
		},
	}, nil
}

func (s *MessageService) ChatSessions(uid uint) ([]map[string]interface{}, error) {
	msgs, err := s.repo.ListRecentChats(uid, 200)
	if err != nil {
		return nil, err
	}
	type session struct {
		OrderID       uint
		PeerUserID    uint
		LastMessage   string
		LastMessageAt string
		LastMessageTS int64
		UnreadCount   int64
	}
	sessionMap := make(map[string]*session)
	peerIDs := make([]uint, 0)
	seenPeers := make(map[uint]bool)
	for _, msg := range msgs {
		peerID := msg.SenderID
		if msg.SenderID == uid {
			peerID = msg.ReceiverID
		}
		key := fmt.Sprintf("%d:%d", msg.OrderID, peerID)
		item, ok := sessionMap[key]
		if !ok {
			item = &session{
				OrderID:       msg.OrderID,
				PeerUserID:    peerID,
				LastMessage:   strings.TrimSpace(msg.Content),
				LastMessageAt: msg.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
				LastMessageTS: msg.CreatedAt.UnixNano(),
			}
			sessionMap[key] = item
		}
		if msg.ReceiverID == uid && !msg.Read {
			item.UnreadCount++
		}
		if !seenPeers[peerID] {
			peerIDs = append(peerIDs, peerID)
			seenPeers[peerID] = true
		}
	}
	users, err := s.userRepo.FindByIDs(peerIDs)
	if err != nil {
		return nil, err
	}
	userMap := make(map[uint]model.User, len(users))
	for _, user := range users {
		userMap[user.ID] = user
	}
	sessionList := make([]*session, 0, len(sessionMap))
	for _, item := range sessionMap {
		sessionList = append(sessionList, item)
	}
	sort.Slice(sessionList, func(i, j int) bool {
		return sessionList[i].LastMessageTS > sessionList[j].LastMessageTS
	})
	result := make([]map[string]interface{}, 0, len(sessionList))
	for _, item := range sessionList {
		peer := userMap[item.PeerUserID]
		result = append(result, map[string]interface{}{
			"session_id":      fmt.Sprintf("%d-%d", item.OrderID, item.PeerUserID),
			"order_id":        item.OrderID,
			"peer_user_id":    item.PeerUserID,
			"peer_name":       peer.Name,
			"peer_avatar_url": peer.AvatarURL,
			"last_message":    item.LastMessage,
			"last_message_preview": previewMessage(item.LastMessage),
			"last_message_at": item.LastMessageAt,
			"unread_count":    item.UnreadCount,
			"action_url":      fmt.Sprintf("/pages/chat/detail?order_id=%d", item.OrderID),
		})
	}
	return result, nil
}

func previewMessage(content string) string {
	content = strings.TrimSpace(content)
	runes := []rune(content)
	if len(runes) <= 20 {
		return content
	}
	return string(runes[:20]) + "..."
}

func decorateNotifications(list []model.Notification) []map[string]interface{} {
	items := make([]map[string]interface{}, 0, len(list))
	for _, item := range list {
		items = append(items, map[string]interface{}{
			"id":              item.ID,
			"type":            item.Type,
			"biz_type":        item.BizType,
			"biz_id":          item.BizID,
			"title":           item.Title,
			"content":         item.Content,
			"preview":         previewMessage(item.Content),
			"icon":            item.Icon,
			"action_url":      item.ActionURL,
			"read":            item.Read,
			"created_at":      item.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			"created_at_text": humanizeTime(item.CreatedAt),
		})
	}
	return items
}

func firstNotification(list []map[string]interface{}) map[string]interface{} {
	if len(list) == 0 {
		return nil
	}
	return list[0]
}

func humanizeTime(t time.Time) string {
	diff := time.Since(t)
	switch {
	case diff < time.Minute:
		return "刚刚"
	case diff < time.Hour:
		return fmt.Sprintf("%d分钟前", int(diff.Minutes()))
	case diff < 24*time.Hour:
		return fmt.Sprintf("%d小时前", int(diff.Hours()))
	default:
		return fmt.Sprintf("%d天前", int(diff.Hours()/24))
	}
}
