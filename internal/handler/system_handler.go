package handler

import (
	"github.com/gin-gonic/gin"
)

type SystemHandler struct {
	*Handler
}

func NewSystemHandler(h *Handler) *SystemHandler {
	return &SystemHandler{Handler: h}
}

func (h *SystemHandler) GetConfig(c *gin.Context) {
	Success(c, h.services.System.GetConfig())
}

func (h *SystemHandler) GetBanners(c *gin.Context) {
	Success(c, h.services.System.GetBanners())
}

func (h *SystemHandler) GetVersion(c *gin.Context) {
	Success(c, h.services.System.GetVersion())
}

func (h *SystemHandler) GetUploadToken(c *gin.Context) {
	Success(c, h.services.System.GetUploadToken())
}

func (h *SystemHandler) UploadFile(c *gin.Context) {
	// 实现文件上传逻辑
	Success(c, gin.H{"url": "/uploads/mock.png"})
}
