package handler

import (
	"errands-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	*Handler
}

func NewUserHandler(h *Handler) *UserHandler {
	return &UserHandler{Handler: h}
}

type registerReq struct {
	Phone    string `json:"phone" binding:"required,min=6,max=20"`
	Password string `json:"password" binding:"required,min=6,max=64"`
	Name     string `json:"name" binding:"required,max=100"`
	Role     string `json:"role" binding:"omitempty,oneof=user courier"`
}

func (h *UserHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	u, err := h.services.User.Register(req.Phone, req.Password, req.Name, req.Role)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, u)
}

type loginReq struct {
	Phone    string `json:"phone" binding:"required,min=6,max=20"`
	Password string `json:"password" binding:"required,min=6,max=64"`
}

func (h *UserHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	token, u, err := h.services.User.Login(req.Phone, req.Password)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"token": token, "user": u})
}

type wxLoginReq struct {
	Phone string `json:"phone" binding:"required,min=6,max=20"`
	Name  string `json:"name" binding:"omitempty,max=100"`
}

func (h *UserHandler) WXLogin(c *gin.Context) {
	var req wxLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	token, u, err := h.services.User.WXLogin(req.Phone, req.Name)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"token": token, "user": u})
}

func (h *UserHandler) Me(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	u, err := h.services.User.GetProfile(uid)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, u)
}

func (h *UserHandler) Dashboard(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	data, err := h.services.Portal.Dashboard(uid)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, data)
}

type updateMeReq struct {
	Name      string `json:"name" binding:"required,max=100"`
	AvatarURL string `json:"avatar_url" binding:"omitempty,max=255"`
}

func (h *UserHandler) UpdateMe(c *gin.Context) {
	var req updateMeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	u, err := h.services.User.UpdateProfile(uid, req.Name, req.AvatarURL)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, u)
}

type changePasswordReq struct {
	OldPassword string `json:"old_password" binding:"required,min=6,max=64"`
	NewPassword string `json:"new_password" binding:"required,min=6,max=64"`
}

func (h *UserHandler) ChangePassword(c *gin.Context) {
	var req changePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	uid := c.GetUint(middleware.ContextUserID)
	if err := h.services.User.ChangePassword(uid, req.OldPassword, req.NewPassword); err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"changed": true})
}

type refreshTokenReq struct {
	Token string `json:"token"`
}

func (h *UserHandler) RefreshToken(c *gin.Context) {
	var req refreshTokenReq
	if err := c.ShouldBindJSON(&req); err != nil && err.Error() != "EOF" {
		BadRequest(c, err)
		return
	}
	token := req.Token
	if token == "" {
		var err error
		token, err = bearerToken(c)
		if err != nil {
			HandleError(c, err)
			return
		}
	}
	newToken, user, err := h.services.User.RefreshToken(token)
	if err != nil {
		HandleError(c, err)
		return
	}
	Success(c, gin.H{"token": newToken, "user": user})
}

func (h *UserHandler) Logout(c *gin.Context) {
	Success(c, gin.H{"logged_out": true})
}
