package handler

import (
	"errands-backend/internal/middleware"
	"errands-backend/internal/model"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ReviewHandler struct {
	*Handler
}

func NewReviewHandler(h *Handler) *ReviewHandler {
	return &ReviewHandler{Handler: h}
}

func (h *ReviewHandler) Create(c *gin.Context) {
	var r model.Review
	if err := c.ShouldBindJSON(&r); err != nil {
		BadRequest(c, err)
		return
	}
	r.UserID = c.GetUint(middleware.ContextUserID)
	if err := h.services.Review.Create(&r); err != nil {
		BadRequest(c, err)
		return
	}
	Success(c, r)
}

func (h *ReviewHandler) ListByCourier(c *gin.Context) {
	cid, _ := strconv.Atoi(c.Param("courier_user_id"))
	list, err := h.services.Review.ListByCourier(uint(cid))
	if err != nil {
		ServerError(c, err)
		return
	}
	Success(c, list)
}

func (h *ReviewHandler) ListMy(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	list, err := h.services.Review.ListByUser(uid)
	if err != nil {
		ServerError(c, err)
		return
	}
	Success(c, list)
}
