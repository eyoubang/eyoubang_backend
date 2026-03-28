package handler

import (
	"errands-backend/internal/middleware"
	"errands-backend/internal/model"

	"github.com/gin-gonic/gin"
)

type RiderHandler struct {
	*Handler
}

func NewRiderHandler(h *Handler) *RiderHandler {
	return &RiderHandler{Handler: h}
}

func (h *RiderHandler) UpsertProfile(c *gin.Context) {
	var cp model.CourierProfile
	if err := c.ShouldBindJSON(&cp); err != nil {
		BadRequest(c, err)
		return
	}
	cp.UserID = c.GetUint(middleware.ContextUserID)
	if err := h.services.Rider.UpsertProfile(&cp); err != nil {
		BadRequest(c, err)
		return
	}
	Success(c, cp)
}

func (h *RiderHandler) Me(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	cp, err := h.services.Rider.GetProfile(uid)
	if err != nil {
		ServerError(c, err)
		return
	}
	Success(c, cp)
}

type onlineReq struct {
	Online bool `json:"online"`
}

func (h *RiderHandler) SetOnline(c *gin.Context) {
	var req onlineReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	if err := h.services.Rider.SetOnline(uid, req.Online); err != nil {
		BadRequest(c, err)
		return
	}
	Success(c, nil)
}

type locationReq struct {
	Lat float64 `json:"lat" binding:"required"`
	Lng float64 `json:"lng" binding:"required"`
}

func (h *RiderHandler) ReportLocation(c *gin.Context) {
	var req locationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	if err := h.services.Rider.ReportLocation(uid, req.Lat, req.Lng); err != nil {
		BadRequest(c, err)
		return
	}
	Success(c, nil)
}
