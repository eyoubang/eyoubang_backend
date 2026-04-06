package handler

import (
	"errors"
	"net/http"

	"errands-backend/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

func Error(c *gin.Context, code int, msg string) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: msg,
	})
}

func BadRequest(c *gin.Context, err error) {
	Error(c, 400, err.Error())
}

func Unauthorized(c *gin.Context, msg string) {
	c.JSON(http.StatusUnauthorized, Response{
		Code:    401,
		Message: msg,
	})
}

func Forbidden(c *gin.Context, msg string) {
	c.JSON(http.StatusForbidden, Response{
		Code:    403,
		Message: msg,
	})
}

func NotFound(c *gin.Context, msg string) {
	c.JSON(http.StatusNotFound, Response{
		Code:    404,
		Message: msg,
	})
}

func Conflict(c *gin.Context, msg string) {
	c.JSON(http.StatusConflict, Response{
		Code:    409,
		Message: msg,
	})
}

func ServerError(c *gin.Context, err error) {
	c.JSON(http.StatusInternalServerError, Response{
		Code:    500,
		Message: err.Error(),
	})
}

func HandleError(c *gin.Context, err error) {
	switch {
	case err == nil:
		return
	case errors.Is(err, gorm.ErrRecordNotFound), errors.Is(err, model.ErrNotFound):
		NotFound(c, err.Error())
	case errors.Is(err, model.ErrUnauthorized):
		Unauthorized(c, err.Error())
	case errors.Is(err, model.ErrForbidden):
		Forbidden(c, err.Error())
	case errors.Is(err, model.ErrConflict), errors.Is(err, model.ErrInvalidStatus):
		Conflict(c, err.Error())
	case errors.Is(err, model.ErrBadRequest):
		BadRequest(c, err)
	default:
		ServerError(c, err)
	}
}
