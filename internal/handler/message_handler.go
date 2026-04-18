package handler

import (
	"errands-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

type MessageHandler struct {
	*Handler
}

type readChatReq struct {
	OrderID uint `json:"order_id" binding:"required"`
}

func NewMessageHandler(h *Handler) *MessageHandler {
	return &MessageHandler{Handler: h}
}

func (h *MessageHandler) ChatHistory(c *gin.Context) {
	orderID, err := parseRequiredUintQuery(c, "order_id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	role := c.GetString(middleware.ContextRole)
	msgs, err := h.services.Message.ChatHistory(orderID, uid, role)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, msgs)
}

func (h *MessageHandler) UnreadChatCount(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	count, err := h.services.Message.UnreadChatCount(uid)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"count": count})
}

func (h *MessageHandler) ListNotifications(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	page, size := parsePageSize(c)
	list, err := h.services.Message.ListNotifications(uid, c.DefaultQuery("type", "all"), page, size)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, list)
}

func (h *MessageHandler) GetNotification(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	data, err := h.services.Message.NotificationDetail(uid, id)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, data)
}

func (h *MessageHandler) UnreadNotificationCount(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	count, err := h.services.Message.UnreadNotificationCount(uid)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"count": count})
}

func (h *MessageHandler) ReadNotification(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	if err := h.services.Message.ReadNotification(id, uid); err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"read": true})
}

func (h *MessageHandler) ReadAllNotifications(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	if err := h.services.Message.ReadAllNotifications(uid); err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"read_all": true})
}

func (h *MessageHandler) Overview(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	data, err := h.services.Message.Overview(uid)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, data)
}

func (h *MessageHandler) OverviewDetail(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	data, err := h.services.Message.OverviewDetail(uid)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, data)
}

func (h *MessageHandler) Sessions(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	data, err := h.services.Message.ChatSessions(uid)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, data)
}

func (h *MessageHandler) ReadChat(c *gin.Context) {
	var req readChatReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	role := c.GetString(middleware.ContextRole)
	data, err := h.services.Message.ReadChat(uid, req.OrderID, role)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, data)
}
