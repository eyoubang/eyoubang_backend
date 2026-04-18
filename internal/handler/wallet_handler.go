package handler

import (
	"errands-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

type WalletHandler struct {
	*Handler
}

func NewWalletHandler(h *Handler) *WalletHandler {
	return &WalletHandler{Handler: h}
}

type walletAmountReq struct {
	AmountFen int64 `json:"amount_fen" binding:"required,gt=0"`
	BizKey    string `json:"biz_key" binding:"omitempty,max=128"`
}

func (h *WalletHandler) Summary(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	data, err := h.services.Wallet.Summary(uid)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, data)
}

func (h *WalletHandler) Transactions(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	page, size := parsePageSize(c)
	data, err := h.services.Wallet.Transactions(uid, c.DefaultQuery("type", "all"), page, size)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, data)
}

func (h *WalletHandler) Operations(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	page, size := parsePageSize(c)
	data, err := h.services.Wallet.Operations(uid, c.DefaultQuery("type", "all"), page, size)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, data)
}

func (h *WalletHandler) OperationDetail(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	data, err := h.services.Wallet.OperationDetail(uid, id)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, data)
}

func (h *WalletHandler) Recharge(c *gin.Context) {
	var req walletAmountReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	result, err := h.services.Wallet.Recharge(uid, req.AmountFen, req.BizKey)
	if err != nil {
		HandleError(c, err)
		return
	}
	summary, err := h.services.Wallet.Summary(uid)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"result": result, "summary": summary})
}

func (h *WalletHandler) Withdraw(c *gin.Context) {
	var req walletAmountReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	result, err := h.services.Wallet.Withdraw(uid, req.AmountFen, req.BizKey)
	if err != nil {
		HandleError(c, err)
		return
	}
	summary, err := h.services.Wallet.Summary(uid)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"result": result, "summary": summary})
}
