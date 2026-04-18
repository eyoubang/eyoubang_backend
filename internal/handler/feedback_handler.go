package handler

import (
	"errands-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

type FeedbackHandler struct {
	*Handler
}

func NewFeedbackHandler(h *Handler) *FeedbackHandler {
	return &FeedbackHandler{Handler: h}
}

type createFeedbackReq struct {
	Type        string   `json:"type" binding:"required,max=32"`
	Content     string   `json:"content" binding:"required,max=500"`
	Contact     string   `json:"contact" binding:"omitempty,max=50"`
	Attachments []string `json:"attachments"`
}

func (h *FeedbackHandler) Types(c *gin.Context) {
	Success(c, h.services.Feedback.Types())
}

func (h *FeedbackHandler) Submit(c *gin.Context) {
	var req createFeedbackReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	feedback, err := h.services.Feedback.Submit(uid, req.Type, req.Content, req.Contact, req.Attachments)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{
		"id":           feedback.ID,
		"type":         feedback.Type,
		"status":       feedback.Status,
		"submitted_at": feedback.SubmittedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}
