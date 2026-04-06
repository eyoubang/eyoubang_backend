package handler

import (
	"errands-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	*Handler
}

func NewPaymentHandler(h *Handler) *PaymentHandler {
	return &PaymentHandler{Handler: h}
}

func (h *PaymentHandler) Create(c *gin.Context) {
	orderID, err := parseUintParam(c, "order_id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	order, err := h.services.Order.GetForUser(orderID, uid, middlewareRoleUser(c))
	if err != nil {
		HandleError(c, err)
		return
	}

	p, err := h.services.Payment.Create(orderID, order.AmountFen)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"out_trade_no": p.OutTradeNo, "mock_pay_url": "/api/v1/payments/callback"})
}

func (h *PaymentHandler) Get(c *gin.Context) {
	orderID, err := parseUintParam(c, "order_id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	if _, err := h.services.Order.GetForUser(orderID, uid, middlewareRoleUser(c)); err != nil {
		HandleError(c, err)
		return
	}
	p, err := h.services.Payment.Get(orderID)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, p)
}

type callbackReq struct {
	OutTradeNo  string `json:"out_trade_no" binding:"required,max=64"`
	WechatTxnID string `json:"wechat_txn_id" binding:"required,max=64"`
	AmountFen   int64  `json:"amount_fen" binding:"required,gt=0"`
	Signature   string `json:"signature" binding:"required,len=64"`
}

func (h *PaymentHandler) Callback(c *gin.Context) {
	var req callbackReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	if err := h.services.Payment.VerifyCallbackSignature(req.OutTradeNo, req.WechatTxnID, req.AmountFen, req.Signature); err != nil {
		HandleError(c, err)
		return
	}
	if err := h.services.Payment.HandleCallback(req.OutTradeNo, req.WechatTxnID, req.AmountFen); err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"ok": true})
}

func (h *PaymentHandler) Refund(c *gin.Context) {
	orderID, err := parseUintParam(c, "order_id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	if _, err := h.services.Order.GetForUser(orderID, uid, middlewareRoleUser(c)); err != nil {
		HandleError(c, err)
		return
	}
	p, err := h.services.Payment.Refund(orderID)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, p)
}

func middlewareRoleUser(c *gin.Context) string {
	return c.GetString(middleware.ContextRole)
}
