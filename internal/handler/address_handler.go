package handler

import (
	"errands-backend/internal/middleware"
	"errands-backend/internal/model"

	"github.com/gin-gonic/gin"
)

type AddressHandler struct {
	*Handler
}

func NewAddressHandler(h *Handler) *AddressHandler {
	return &AddressHandler{Handler: h}
}

type addressReq struct {
	Tag       string  `json:"tag" binding:"omitempty,max=30"`
	Contact   string  `json:"contact" binding:"required,max=100"`
	Phone     string  `json:"phone" binding:"required,min=6,max=20"`
	Province  string  `json:"province" binding:"required,max=50"`
	City      string  `json:"city" binding:"required,max=50"`
	Detail    string  `json:"detail" binding:"required,max=255"`
	Latitude  float64 `json:"latitude" binding:"required,gte=-90,lte=90"`
	Longitude float64 `json:"longitude" binding:"required,gte=-180,lte=180"`
	IsDefault bool    `json:"is_default"`
}

func (h *AddressHandler) Create(c *gin.Context) {
	var req addressReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	addr := model.Address{
		Tag:       req.Tag,
		Contact:   req.Contact,
		Phone:     req.Phone,
		Province:  req.Province,
		City:      req.City,
		Detail:    req.Detail,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
		IsDefault: req.IsDefault,
	}
	addr.UserID = c.GetUint(middleware.ContextUserID)
	if err := h.services.Address.Create(&addr); err != nil {
		HandleError(c, err)
		return
	}
	Success(c, addr)
}

func (h *AddressHandler) List(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	list, err := h.services.Address.List(uid)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, list)
}

func (h *AddressHandler) Update(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	var req addressReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	addr := model.Address{
		ID:        id,
		Tag:       req.Tag,
		Contact:   req.Contact,
		Phone:     req.Phone,
		Province:  req.Province,
		City:      req.City,
		Detail:    req.Detail,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
		IsDefault: req.IsDefault,
	}
	addr.UserID = c.GetUint(middleware.ContextUserID)
	if err := h.services.Address.Update(&addr); err != nil {
		HandleError(c, err)
		return
	}
	Success(c, addr)
}

func (h *AddressHandler) Delete(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	if err := h.services.Address.Delete(id, uid); err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"deleted": true})
}

func (h *AddressHandler) SetDefault(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	if err := h.services.Address.SetDefault(id, uid); err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"is_default": true})
}
