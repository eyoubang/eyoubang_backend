package handler

import (
	"errands-backend/internal/auth"
	"errands-backend/internal/middleware"
	"errands-backend/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func NewRouter(h *Handler, db *gorm.DB, redis *redis.Client, jwt *auth.JWT) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.RequestID())

	userH := NewUserHandler(h)
	addrH := NewAddressHandler(h)
	orderH := NewOrderHandler(h)
	riderH := NewRiderHandler(h)
	paymentH := NewPaymentHandler(h)
	messageH := NewMessageHandler(h)
	reviewH := NewReviewHandler(h)
	systemH := NewSystemHandler(h)
	healthH := NewHealthHandler(db, redis)

	r.Static("/uploads", h.services.System.GetUploadDir())
	r.GET("/healthz", healthH.Liveness)
	r.GET("/readyz", healthH.Readiness)

	// Auth
	auth := r.Group("/api/v1/auth")
	{
		auth.POST("/register", userH.Register)
		auth.POST("/login", userH.Login)
		auth.POST("/wx-login", userH.WXLogin)
		auth.POST("/refresh", userH.RefreshToken)
		auth.POST("/logout", userH.Logout)
	}

	// Payment Callback
	r.POST("/api/v1/payments/callback", paymentH.Callback)

	// API
	api := r.Group("/api/v1")
	api.Use(middleware.Auth(jwt))
	{
		// Users
		api.GET("/users/me", userH.Me)
		api.PATCH("/users/me", userH.UpdateMe)
		api.POST("/users/password", userH.ChangePassword)

		// Addresses
		api.POST("/users/addresses", addrH.Create)
		api.GET("/users/addresses", addrH.List)
		api.PATCH("/users/addresses/:id", addrH.Update)
		api.DELETE("/users/addresses/:id", addrH.Delete)
		api.POST("/users/addresses/:id/default", addrH.SetDefault)

		// Couriers
		courier := api.Group("/couriers")
		courier.Use(middleware.RequireRoles(model.RoleCourier))
		{
			courier.POST("/profile", riderH.UpsertProfile)
			courier.POST("/online", riderH.SetOnline)
			courier.POST("/location", riderH.ReportLocation)
			courier.GET("/me", riderH.Me)
		}

		// Orders
		api.POST("/orders", middleware.RequireRoles(model.RoleUser), orderH.Create)
		api.GET("/orders", orderH.List)
		api.GET("/orders/:id", orderH.Get)
		api.GET("/orders/:id/events", orderH.ListEvents)
		api.POST("/orders/:id/cancel", middleware.RequireRoles(model.RoleUser), orderH.Cancel)
		api.POST("/orders/:id/accept", middleware.RequireRoles(model.RoleCourier), orderH.Accept)
		api.POST("/orders/:id/status", middleware.RequireRoles(model.RoleCourier), orderH.UpdateStatus)
		api.POST("/dispatch/auto/:id", middleware.RequireRoles(model.RoleUser), orderH.AutoDispatch)

		// Payments
		api.POST("/payments/:order_id/create", middleware.RequireRoles(model.RoleUser), paymentH.Create)
		api.GET("/payments/:order_id", middleware.RequireRoles(model.RoleUser), paymentH.Get)
		api.POST("/payments/:order_id/refund", middleware.RequireRoles(model.RoleUser), paymentH.Refund)

		// Notifications
		api.GET("/notifications", messageH.ListNotifications)
		api.GET("/notifications/unread-count", messageH.UnreadNotificationCount)
		api.POST("/notifications/:id/read", messageH.ReadNotification)
		api.POST("/notifications/read-all", messageH.ReadAllNotifications)

		// Reviews
		api.POST("/reviews", middleware.RequireRoles(model.RoleUser), reviewH.Create)
		api.GET("/reviews/courier/:courier_user_id", reviewH.ListByCourier)
		api.GET("/reviews/mine", reviewH.ListMy)

		// Upload
		api.POST("/files/upload", systemH.UploadFile)
		api.GET("/files/token", systemH.GetUploadToken)

		// Chat
		api.GET("/chat/history", messageH.ChatHistory)
		api.GET("/chat/unread-count", messageH.UnreadChatCount)

		// System
		api.GET("/system/config", systemH.GetConfig)
		api.GET("/system/banner", systemH.GetBanners)
		api.GET("/system/version", systemH.GetVersion)
	}

	return r
}
