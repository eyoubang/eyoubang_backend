package middleware

import (
	"net/http"
	"strings"

	"errands-backend/internal/auth"

	"github.com/gin-gonic/gin"
)

const (
	ContextUserID = "user_id"
	ContextRole   = "role"
)

type response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func abort(c *gin.Context, status, code int, msg string) {
	c.AbortWithStatusJSON(status, response{
		Code:    code,
		Message: msg,
	})
}

func Auth(jwtSvc *auth.JWT) gin.HandlerFunc {
	return func(c *gin.Context) {
		authz := c.GetHeader("Authorization")
		if authz == "" || !strings.HasPrefix(authz, "Bearer ") {
			abort(c, http.StatusUnauthorized, 401, "missing or invalid authorization")
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(authz, "Bearer "))
		if token == "" {
			abort(c, http.StatusUnauthorized, 401, "missing or invalid authorization")
			return
		}
		claims, err := jwtSvc.Parse(token)
		if err != nil {
			abort(c, http.StatusUnauthorized, 401, "invalid token")
			return
		}
		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextRole, claims.Role)
		c.Next()
	}
}

func RequireRoles(roles ...string) gin.HandlerFunc {
	allow := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allow[role] = struct{}{}
	}
	return func(c *gin.Context) {
		role, _ := c.Get(ContextRole)
		roleStr, ok := role.(string)
		if !ok {
			abort(c, http.StatusUnauthorized, 401, "missing role")
			return
		}
		if _, ok = allow[roleStr]; !ok {
			abort(c, http.StatusForbidden, 403, "insufficient role")
			return
		}
		c.Next()
	}
}
