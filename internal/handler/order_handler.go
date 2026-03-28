package handler

import (
	"errands-backend/internal/middleware"
	"errands-backend/internal/model"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	*Handler
}

func NewOrderHandler(h *Handler) *OrderHandler {
	return &OrderHandler{Handler: h}
}

func (h *OrderHandler) Create(c *gin.Context) {
	var order model.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		BadRequest(c, err)
		return
	}
	order.UserID = c.GetUint(middleware.ContextUserID)
	if err := h.services.Order.Create(&order); err != nil {
		BadRequest(c, err)
		return
	}
	Success(c, order)
}

func (h *OrderHandler) List(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	role := c.GetString(middleware.ContextUserRole)
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, err := h.services.Order.List(uid, role, status, page, size)
	if err != nil {
		ServerError(c, err)
		return
	}
	Success(c, list)
}

func (h *OrderHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	order, err := h.services.Order.Get(uint(id))
	if err != nil {
		ServerError(c, err)
		return
	}
	Success(c, order)
}

func (h *OrderHandler) ListEvents(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	events, err := h.services.Order.ListEvents(uint(id))
	if err != nil {
		ServerError(c, err)
		return
	}
	Success(c, events)
}

func (h *OrderHandler) Cancel(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	uid := c.GetUint(middleware.ContextUserID)
	if err := h.services.Order.Cancel(uint(id), uid); err != nil {
		BadRequest(c, err)
		return
	}
	Success(c, nil)
}

func (h *OrderHandler) Accept(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	uid := c.GetUint(middleware.ContextUserID)
	if err := h.services.Order.Accept(uint(id), uid); err != nil {
		BadRequest(c, err)
		return
	}
	Success(c, nil)
}

type updateStatusReq struct {
	Status string `json:"status" binding:"required"`
}

func (h *OrderHandler) UpdateStatus(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	uid := c.GetUint(middleware.ContextUserID)
	var req updateStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	if err := h.services.Order.UpdateStatus(uint(id), uid, req.Status); err != nil {
		BadRequest(c, err)
		return
	}
	Success(c, nil)
}

func (h *OrderHandler) AutoDispatch(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.services.Order.AutoDispatch(uint(id)); err != nil {
		ServerError(c, err)
		return
	}
	Success(c, nil)
}
