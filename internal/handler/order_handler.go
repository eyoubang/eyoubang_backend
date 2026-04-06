package handler

import (
	"errands-backend/internal/middleware"
	"errands-backend/internal/model"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	*Handler
}

func NewOrderHandler(h *Handler) *OrderHandler {
	return &OrderHandler{Handler: h}
}

type createOrderReq struct {
	PickupAddress      string  `json:"pickup_address" binding:"required,max=255"`
	PickupLat          float64 `json:"pickup_lat" binding:"required,gte=-90,lte=90"`
	PickupLng          float64 `json:"pickup_lng" binding:"required,gte=-180,lte=180"`
	DropoffAddress     string  `json:"dropoff_address" binding:"required,max=255"`
	DropoffLat         float64 `json:"dropoff_lat" binding:"required,gte=-90,lte=90"`
	DropoffLng         float64 `json:"dropoff_lng" binding:"required,gte=-180,lte=180"`
	GoodsDesc          string  `json:"goods_desc" binding:"required,max=255"`
	Remark             string  `json:"remark" binding:"omitempty,max=255"`
	DistanceMeter      float64 `json:"distance_meter" binding:"required,gt=0"`
	ExpectedFinishedAt string  `json:"expected_finished_at"`
}

func (h *OrderHandler) Create(c *gin.Context) {
	var req createOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	order := model.Order{
		PickupAddress:  req.PickupAddress,
		PickupLat:      req.PickupLat,
		PickupLng:      req.PickupLng,
		DropoffAddress: req.DropoffAddress,
		DropoffLat:     req.DropoffLat,
		DropoffLng:     req.DropoffLng,
		GoodsDesc:      req.GoodsDesc,
		Remark:         req.Remark,
		DistanceMeter:  req.DistanceMeter,
	}
	order.UserID = c.GetUint(middleware.ContextUserID)
	if err := h.services.Order.Create(&order); err != nil {
		HandleError(c, err)
		return
	}
	Success(c, order)
}

func (h *OrderHandler) List(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	role := c.GetString(middleware.ContextRole)
	status := c.Query("status")
	page, size := parsePageSize(c)
	list, err := h.services.Order.List(uid, role, status, page, size)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, list)
}

func (h *OrderHandler) Get(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	role := c.GetString(middleware.ContextRole)
	order, err := h.services.Order.GetForUser(id, uid, role)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, order)
}

func (h *OrderHandler) ListEvents(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	role := c.GetString(middleware.ContextRole)
	events, err := h.services.Order.ListEventsForUser(id, uid, role)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, events)
}

func (h *OrderHandler) Cancel(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	if err := h.services.Order.Cancel(id, uid); err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"canceled": true})
}

func (h *OrderHandler) Accept(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	if err := h.services.Order.Accept(id, uid); err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"accepted": true})
}

type updateStatusReq struct {
	Status string `json:"status" binding:"required,oneof=assigned picked_up delivered finished canceled"`
}

func (h *OrderHandler) UpdateStatus(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	var req updateStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	if err := h.services.Order.UpdateStatus(id, uid, req.Status); err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"status": req.Status})
}

func (h *OrderHandler) AutoDispatch(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	if err := h.services.Order.AutoDispatch(id, uid); err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"dispatched": true})
}
