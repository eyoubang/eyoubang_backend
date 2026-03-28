package handler

import (
	"errands-backend/internal/middleware"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	*Handler
}

func NewUserHandler(h *Handler) *UserHandler {
	return &UserHandler{Handler: h}
}

type registerReq struct {
	Phone    string `json:"phone" binding:"required"`
	Password string `json:"password" binding:"required"`
	Name     string `json:"name"`
	Role     string `json:"role"`
}

func (h *UserHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	u, err := h.services.User.Register(req.Phone, req.Password, req.Name, req.Role)
	if err != nil {
		BadRequest(c, err)
		return
	}
	Success(c, u)
}

type loginReq struct {
	Phone    string `json:"phone" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *UserHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	token, u, err := h.services.User.Login(req.Phone, req.Password)
	if err != nil {
		Unauthorized(c, err.Error())
		return
	}
	Success(c, gin.H{"token": token, "user": u})
}

type wxLoginReq struct {
	Phone string `json:"phone" binding:"required"`
	Name  string `json:"name"`
}

func (h *UserHandler) WXLogin(c *gin.Context) {
	var req wxLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err)
		return
	}
	token, u, err := h.services.User.WXLogin(req.Phone, req.Name)
	if err != nil {
		ServerError(c, err)
		return
	}
	Success(c, gin.H{"token": token, "user": u})
}

func (h *UserHandler) Me(c *gin.Context) {
	uid := c.GetUint(middleware.ContextUserID)
	u, err := h.services.User.GetProfile(uid)
	if err != nil {
		ServerError(c, err)
		return
	}
	Success(c, u)
}

func (h *UserHandler) UpdateMe(c *gin.Context) {
	// TODO: Implement update profile
	Success(c, nil)
}

func (h *UserHandler) ChangePassword(c *gin.Context) {
	// TODO: Implement change password
	Success(c, nil)
}

func (h *UserHandler) RefreshToken(c *gin.Context) {
	// TODO
	Success(c, nil)
}

func (h *UserHandler) Logout(c *gin.Context) {
	// TODO
	Success(c, nil)
}
