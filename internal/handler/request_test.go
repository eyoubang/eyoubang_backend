package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestParsePageSizeClampsValues(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	req := httptest.NewRequest("GET", "/?page=-1&size=999", nil)
	c.Request = req

	page, size := parsePageSize(c)
	if page != 1 {
		t.Fatalf("expected page 1, got %d", page)
	}
	if size != 100 {
		t.Fatalf("expected size 100, got %d", size)
	}
}

func TestBearerTokenExtractsToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer abc123")
	c.Request = req

	token, err := bearerToken(c)
	if err != nil {
		t.Fatalf("expected token, got %v", err)
	}
	if token != "abc123" {
		t.Fatalf("expected abc123, got %s", token)
	}
}
