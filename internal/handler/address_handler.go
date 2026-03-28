package handler

import (
	"errands-backend/internal/middleware"
	"errands-backend/internal/model"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AddressHandler struct {
	*Handler
}

func NewAddressHandler(h *Handler) *AddressHandler {
	return &AddressHandler{Handler: h}
}

func (h *AddressHandler) Create(c *gin.Context) {
	var addr model.Address
	if err := c.ShouldBindJSON(&addr); err != nil {
		BadRequest(c, err)
		return
	}
	addr.UserID = c.GetUint(middleware.ContextUserID)
	if err := h.services.Address.Create(&addr); err != nil {
		BadRequest(c, err)
		return
	}
	Success(c, addr)
}

func (h *AddressHandler) List(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	list, err := h.services.Address.List(uid)
	if err != nil {
		ServerError(c, err)
		return
	}
	Success(c, list)
}

func (h *AddressHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var addr model.Address
	if err := c.ShouldBindJSON(&addr); err != nil {
		BadRequest(c, err)
		return
	}
	addr.ID = uint(id)
	addr.UserID = c.GetUint(middleware.ContextUserID)
	if err := h.services.Address.Update(&addr); err != nil {
		BadRequest(c, err)
		return
	}
	Success(c, addr)
}

func (h *AddressHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	uid := c.GetUint(middleware.ContextUserID)
	if err := h.services.Address.Delete(uint(id), uid); err != nil {
		BadRequest(c, err)
		return
	}
	Success(c, nil)
}

func (h *AddressHandler) SetDefault(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	uid := c.GetUint(middleware.ContextUserID)
	if err := h.services.Address.SetDefault(uint(id), uid); err != nil {
		BadRequest(c, err)
		return
	}
	Success(c, nil)
}
