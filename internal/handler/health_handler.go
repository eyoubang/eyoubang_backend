package handler

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type HealthHandler struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewHealthHandler(db *gorm.DB, redis *redis.Client) *HealthHandler {
	return &HealthHandler{
		db:    db,
		redis: redis,
	}
}

func (h *HealthHandler) Liveness(c *gin.Context) {
	Success(c, gin.H{"status": "ok"})
}

func (h *HealthHandler) Readiness(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if err := h.checkDB(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, Response{
			Code:    http.StatusServiceUnavailable,
			Message: err.Error(),
		})
		return
	}
	if err := h.checkRedis(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, Response{
			Code:    http.StatusServiceUnavailable,
			Message: err.Error(),
		})
		return
	}

	Success(c, gin.H{
		"status": "ready",
		"mysql":  "ok",
		"redis":  "ok",
	})
}

func (h *HealthHandler) checkDB(ctx context.Context) error {
	sqlDB, err := h.db.WithContext(ctx).DB()
	if err != nil {
		return fmt.Errorf("mysql unavailable: %w", err)
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("mysql unavailable: %w", err)
	}
	return nil
}

func (h *HealthHandler) checkRedis(ctx context.Context) error {
	if err := h.redis.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis unavailable: %w", err)
	}
	return nil
}
