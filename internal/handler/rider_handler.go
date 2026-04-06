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

type courierProfileReq struct {
	RealName    string `json:"real_name" binding:"required,max=100"`
	IDCard      string `json:"id_card" binding:"required,max=64"`
	Certificate string `json:"certificate" binding:"omitempty,max=255"`
}

func (h *RiderHandler) UpsertProfile(c *gin.Context) {
	var req courierProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	cp := model.CourierProfile{
		RealName:    req.RealName,
		IDCard:      req.IDCard,
		Certificate: req.Certificate,
	}
	cp.UserID = c.GetUint(middleware.ContextUserID)
	if err := h.services.Rider.UpsertProfile(&cp); err != nil {
		HandleError(c, err)
		return
	}
	Success(c, cp)
}

func (h *RiderHandler) Me(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	cp, err := h.services.Rider.GetProfile(uid)
	if err != nil {
		HandleError(c, err)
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
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"online": req.Online})
}

type locationReq struct {
	Lat float64 `json:"lat" binding:"required,gte=-90,lte=90"`
	Lng float64 `json:"lng" binding:"required,gte=-180,lte=180"`
}

func (h *RiderHandler) ReportLocation(c *gin.Context) {
	var req locationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	if err := h.services.Rider.ReportLocation(uid, req.Lat, req.Lng); err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"lat": req.Lat, "lng": req.Lng})
}
