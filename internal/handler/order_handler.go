package handler

import (
	"encoding/json"
	"errands-backend/internal/middleware"
	"errands-backend/internal/model"
	"time"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	*Handler
}

func NewOrderHandler(h *Handler) *OrderHandler {
	return &OrderHandler{Handler: h}
}

type createOrderReq struct {
	ServiceType        string  `json:"service_type" binding:"omitempty,oneof=express_pickup canteen_purchase print_copy general_errand"`
	PickupAddress      string  `json:"pickup_address" binding:"required,max=255"`
	PickupLat          float64 `json:"pickup_lat" binding:"required,gte=-90,lte=90"`
	PickupLng          float64 `json:"pickup_lng" binding:"required,gte=-180,lte=180"`
	DropoffAddress     string  `json:"dropoff_address" binding:"required,max=255"`
	DropoffLat         float64 `json:"dropoff_lat" binding:"required,gte=-90,lte=90"`
	DropoffLng         float64 `json:"dropoff_lng" binding:"required,gte=-180,lte=180"`
	PickupCode         string  `json:"pickup_code" binding:"omitempty,max=64"`
	GoodsDesc          string  `json:"goods_desc" binding:"required,max=255"`
	Remark             string  `json:"remark" binding:"omitempty,max=255"`
	Attachments        []string `json:"attachments"`
	DistanceMeter      float64 `json:"distance_meter" binding:"required,gt=0"`
	RewardFen          int64   `json:"reward_fen" binding:"omitempty,gte=0"`
	RewardOption       string  `json:"reward_option" binding:"omitempty,oneof=economy recommended boost custom"`
	IsUrgent           bool    `json:"is_urgent"`
	ExpectedFinishedAt string  `json:"expected_finished_at"`
}

func (h *OrderHandler) Create(c *gin.Context) {
	var req createOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	order := model.Order{
		ServiceType:    req.ServiceType,
		PickupAddress:  req.PickupAddress,
		PickupLat:      req.PickupLat,
		PickupLng:      req.PickupLng,
		DropoffAddress: req.DropoffAddress,
		DropoffLat:     req.DropoffLat,
		DropoffLng:     req.DropoffLng,
		PickupCode:     req.PickupCode,
		GoodsDesc:      req.GoodsDesc,
		Remark:         req.Remark,
		DistanceMeter:  req.DistanceMeter,
		AmountFen:      req.RewardFen,
		RewardOption:   req.RewardOption,
		IsUrgent:       req.IsUrgent,
	}
	if len(req.Attachments) > 0 {
		raw, err := json.Marshal(req.Attachments)
		if err != nil {
			BadRequest(c, err)
			return
		}
		order.Attachments = string(raw)
	}
	if req.ExpectedFinishedAt != "" {
		expected, err := time.Parse(time.RFC3339, req.ExpectedFinishedAt)
		if err != nil {
			BadRequest(c, err)
			return
		}
		order.ExpectedFinishedAt = expected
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
	serviceType := c.Query("service_type")
	urgentOnly := c.Query("urgent_only") == "true"
	list, err := h.services.Order.List(uid, role, status, serviceType, urgentOnly, page, size)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, list)
}

func (h *OrderHandler) Nearby(c *gin.Context) {
	lat := parseOptionalFloatQuery(c, "lat")
	lng := parseOptionalFloatQuery(c, "lng")
	radiusMeter := parseOptionalFloatQueryWithDefault(c, "radius_meter", 3000)
	page, size := parsePageSize(c)
	data, err := h.services.Order.Nearby(lat, lng, radiusMeter, c.Query("service_type"), c.Query("urgent_only") == "true", page, size, c.Query("cursor"))
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, data)
}

func (h *OrderHandler) Get(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	role := c.GetString(middleware.ContextRole)
	order, err := h.services.Order.GetDetailForUser(id, uid, role)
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

func (h *OrderHandler) ServiceTypes(c *gin.Context) {
	Success(c, h.services.Order.ListServiceTypes())
}
