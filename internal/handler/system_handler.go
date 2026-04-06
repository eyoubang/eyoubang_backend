package handler

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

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
	file, err := c.FormFile("file")
	if err != nil {
		BadRequest(c, err)
		return
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
	default:
		BadRequest(c, fmt.Errorf("unsupported file type"))
		return
	}
	if file.Size == 0 || file.Size > 5*1024*1024 {
		BadRequest(c, fmt.Errorf("file size must be between 1B and 5MB"))
		return
	}
	dir := h.services.System.GetUploadDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		HandleError(c, err)
		return
	}
	fileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	savePath := filepath.Join(dir, fileName)
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{
		"name": file.Filename,
		"url":  "/uploads/" + fileName,
		"size": file.Size,
	})
}
