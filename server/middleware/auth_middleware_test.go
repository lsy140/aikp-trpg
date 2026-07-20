package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"aikp-trpg/server/config"
	"aikp-trpg/server/model"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func setupTestRouter(cfg *config.Config) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(AuthRequired(cfg))
	r.GET("/api/auth/me", func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		c.JSON(http.StatusOK, model.Ok(gin.H{
			"user_id": userID,
		}))
	})
	return r
}

func issueToken(cfg *config.Config, userID uint, email string, expired bool) string {
	exp := time.Now().Add(72 * time.Hour).Unix()
	if expired {
		exp = time.Now().Add(-1 * time.Hour).Unix()
	}
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"exp":     exp,
		"iat":     time.Now().Unix(),
	}
	token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(cfg.JWTSecret))
	return token
}

func TestMiddleware_ValidToken(t *testing.T) {
	cfg := &config.Config{JWTSecret: "test-secret", JWTExpire: 72}
	r := setupTestRouter(cfg)

	token := issueToken(cfg, 42, "test@example.com", false)

	req := httptest.NewRequest("GET", "/api/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d, body=%s", w.Code, http.StatusOK, w.Body.String())
	}
}

func TestMiddleware_NoToken(t *testing.T) {
	cfg := &config.Config{JWTSecret: "test-secret", JWTExpire: 72}
	r := setupTestRouter(cfg)

	req := httptest.NewRequest("GET", "/api/auth/me", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestMiddleware_BadFormat(t *testing.T) {
	cfg := &config.Config{JWTSecret: "test-secret", JWTExpire: 72}
	r := setupTestRouter(cfg)

	req := httptest.NewRequest("GET", "/api/auth/me", nil)
	req.Header.Set("Authorization", "NoBearer token123")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestMiddleware_ExpiredToken(t *testing.T) {
	cfg := &config.Config{JWTSecret: "test-secret", JWTExpire: 72}
	r := setupTestRouter(cfg)

	token := issueToken(cfg, 42, "test@example.com", true)

	req := httptest.NewRequest("GET", "/api/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestMiddleware_InvalidSigningKey(t *testing.T) {
	cfg := &config.Config{JWTSecret: "test-secret", JWTExpire: 72}
	wrongCfg := &config.Config{JWTSecret: "wrong-secret", JWTExpire: 72}
	r := setupTestRouter(cfg)

	token := issueToken(wrongCfg, 42, "test@example.com", false)

	req := httptest.NewRequest("GET", "/api/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d (invalid signature should be rejected)", w.Code, http.StatusUnauthorized)
	}
}
