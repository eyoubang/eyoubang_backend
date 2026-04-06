package handler

import (
	"errands-backend/internal/middleware"
	"errands-backend/internal/model"

	"github.com/gin-gonic/gin"
)

type ReviewHandler struct {
	*Handler
}

func NewReviewHandler(h *Handler) *ReviewHandler {
	return &ReviewHandler{Handler: h}
}

type createReviewReq struct {
	OrderID uint   `json:"order_id" binding:"required,gt=0"`
	Score   int    `json:"score" binding:"required,gte=1,lte=5"`
	Comment string `json:"comment" binding:"omitempty,max=500"`
}

func (h *ReviewHandler) Create(c *gin.Context) {
	var req createReviewReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	r := model.Review{
		OrderID: req.OrderID,
		Score:   req.Score,
		Comment: req.Comment,
	}
	r.UserID = c.GetUint(middleware.ContextUserID)
	if err := h.services.Review.Create(&r); err != nil {
		HandleError(c, err)
		return
	}
	Success(c, r)
}

func (h *ReviewHandler) ListByCourier(c *gin.Context) {
	cid, err := parseUintParam(c, "courier_user_id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	list, err := h.services.Review.ListByCourier(cid)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, list)
}

func (h *ReviewHandler) ListMy(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	list, err := h.services.Review.ListByUser(uid)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, list)
}
