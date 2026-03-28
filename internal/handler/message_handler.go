package handler

import (
	"errands-backend/internal/middleware"
	"strconv"

	"github.com/gin-gonic/gin"
)

type MessageHandler struct {
	*Handler
}

func NewMessageHandler(h *Handler) *MessageHandler {
	return &MessageHandler{Handler: h}
}

// Chat

func (h *MessageHandler) ChatHistory(c *gin.Context) {
	orderID, _ := strconv.Atoi(c.Query("order_id"))
	msgs, err := h.services.Message.ChatHistory(uint(orderID))
	if err != nil {
		ServerError(c, err)
		return
	}
	Success(c, msgs)
}

func (h *MessageHandler) UnreadChatCount(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	count, err := h.services.Message.UnreadChatCount(uid)
	if err != nil {
		ServerError(c, err)
		return
	}
	Success(c, gin.H{"count": count})
}

// Notification

func (h *MessageHandler) ListNotifications(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, err := h.services.Message.ListNotifications(uid, page, size)
	if err != nil {
		ServerError(c, err)
		return
	}
	Success(c, list)
}

func (h *MessageHandler) UnreadNotificationCount(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	count, err := h.services.Message.UnreadNotificationCount(uid)
	if err != nil {
		ServerError(c, err)
		return
	}
	Success(c, gin.H{"count": count})
}

func (h *MessageHandler) ReadNotification(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	uid := c.GetUint(middleware.ContextUserID)
	if err := h.services.Message.ReadNotification(uint(id), uid); err != nil {
		ServerError(c, err)
		return
	}
	Success(c, nil)
}

func (h *MessageHandler) ReadAllNotifications(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	if err := h.services.Message.ReadAllNotifications(uid); err != nil {
		ServerError(c, err)
		return
	}
	Success(c, nil)
}
