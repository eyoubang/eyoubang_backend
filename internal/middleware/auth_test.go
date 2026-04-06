package middleware

import (
	"encoding/json"
	"errands-backend/internal/auth"
	"errands-backend/internal/model"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type authResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func TestAuthRejectsMissingBearerToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/protected", Auth(auth.New("secret")), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rec.Code)
	}
	var resp authResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.Code != 401 {
		t.Fatalf("expected code 401, got %d", resp.Code)
	}
}

func TestAuthAndRequireRolesAcceptValidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtSvc := auth.New("secret")
	token, err := jwtSvc.Sign(7, model.RoleUser)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	router := gin.New()
	router.GET("/protected", Auth(jwtSvc), RequireRoles(model.RoleUser), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"user_id": c.GetUint(ContextUserID),
			"role":    c.GetString(ContextRole),
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
}

func TestRequireRolesRejectsWrongRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtSvc := auth.New("secret")
	token, err := jwtSvc.Sign(9, model.RoleUser)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	router := gin.New()
	router.GET("/courier", Auth(jwtSvc), RequireRoles(model.RoleCourier), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/courier", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", rec.Code)
	}
}
