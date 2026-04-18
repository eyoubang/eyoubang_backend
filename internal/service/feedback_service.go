package service

import (
	"encoding/json"
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
	"strings"
	"time"
)

type FeedbackService struct {
	repo *repository.FeedbackRepository
}

func NewFeedbackService(repo *repository.FeedbackRepository) *FeedbackService {
	return &FeedbackService{repo: repo}
}

func (s *FeedbackService) Types() []map[string]string {
	return []map[string]string{
		{"code": "bug", "name": "问题反馈"},
		{"code": "feature", "name": "功能建议"},
		{"code": "experience", "name": "体验优化"},
		{"code": "complaint", "name": "投诉举报"},
		{"code": "other", "name": "其他"},
	}
}

func (s *FeedbackService) Submit(userID uint, feedbackType, content, contact string, attachments []string) (*model.Feedback, error) {
	feedbackType = strings.TrimSpace(feedbackType)
	content = strings.TrimSpace(content)
	contact = strings.TrimSpace(contact)
	if !isValidFeedbackType(feedbackType) {
		return nil, badRequestf("unsupported feedback type")
	}
	if len(content) < 10 || len(content) > 500 {
		return nil, badRequestf("content length must be 10-500")
	}
	if len(contact) > 50 {
		return nil, badRequestf("contact is too long")
	}
	rawAttachments, err := json.Marshal(attachments)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	feedback := &model.Feedback{
		UserID:      userID,
		Type:        feedbackType,
		Content:     content,
		Contact:     contact,
		Attachments: string(rawAttachments),
		Status:      "submitted",
		SubmittedAt: now,
	}
	if err := s.repo.Create(feedback); err != nil {
		return nil, err
	}
	return feedback, nil
}

func isValidFeedbackType(feedbackType string) bool {
	switch feedbackType {
	case "bug", "feature", "experience", "complaint", "other":
		return true
	default:
		return false
	}
}
