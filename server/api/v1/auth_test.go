package v1

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"aikp-trpg/server/config"
	"aikp-trpg/server/middleware"
	"aikp-trpg/server/model"
	"aikp-trpg/server/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 直接构造 gin engine，避免 import router 包产生循环引用。
func setupTestRouter(t *testing.T) (*gin.Engine, func()) {
	t.Helper()

	gin.SetMode(gin.TestMode)

	dsn := "trpg:trpg@tcp(127.0.0.1:3306)/trpg_backend_test?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := config.OpenWithEnsure(dsn, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("连接测试库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}

	cfg := &config.Config{JWTSecret: "test-secret", JWTExpire: 72}
	authSvc := service.NewAuthService(db, cfg)
	authAPI := NewAuthAPI(authSvc)

	r := gin.New()
	r.Use(gin.Recovery())

	auth := r.Group("/api/auth")
	{
		auth.POST("/register", authAPI.Register)
		auth.POST("/login", authAPI.Login)

		protected := auth.Group("")
		protected.Use(middleware.AuthRequired(cfg))
		{
			protected.GET("/me", authAPI.Me)
		}
	}

	cleanup := func() { db.Exec("DELETE FROM users") }
	return r, cleanup
}

func doJSON(method, url string, body interface{}, r *gin.Engine) *httptest.ResponseRecorder {
	var reqBody string
	if body != nil {
		b, _ := json.Marshal(body)
		reqBody = string(b)
	}
	req := httptest.NewRequest(method, url, strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func doWithToken(method, url string, body interface{}, token string, r *gin.Engine) *httptest.ResponseRecorder {
	var reqBody string
	if body != nil {
		b, _ := json.Marshal(body)
		reqBody = string(b)
	}
	req := httptest.NewRequest(method, url, strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func parseResp(t *testing.T, w *httptest.ResponseRecorder) model.Response {
	t.Helper()
	var resp model.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("解析响应失败: %v", err)
	}
	return resp
}

func extractData[T any](t *testing.T, resp model.Response) T {
	t.Helper()
	b, _ := json.Marshal(resp.Data)
	var v T
	json.Unmarshal(b, &v)
	return v
}

// ---------- 测试用例 ----------

func TestAPI_Register_Success(t *testing.T) {
	r, cleanup := setupTestRouter(t)
	defer cleanup()

	w := doJSON("POST", "/api/auth/register", model.RegisterRequest{
		Email: "api@example.com", Password: "123456", Nickname: "API测试",
	}, r)

	if w.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", w.Code, http.StatusCreated)
	}

	resp := parseResp(t, w)
	if resp.Code != 0 {
		t.Errorf("code = %d, want 0, msg=%s", resp.Code, resp.Msg)
	}
}

func TestAPI_Register_Duplicate(t *testing.T) {
	r, cleanup := setupTestRouter(t)
	defer cleanup()

	req := model.RegisterRequest{Email: "dup2@example.com", Password: "123456", Nickname: "A"}
	doJSON("POST", "/api/auth/register", req, r)
	w := doJSON("POST", "/api/auth/register", req, r)

	if w.Code != http.StatusConflict {
		t.Errorf("status = %d, want %d", w.Code, http.StatusConflict)
	}
}

func TestAPI_Register_BadRequest(t *testing.T) {
	r, cleanup := setupTestRouter(t)
	defer cleanup()

	w := doJSON("POST", "/api/auth/register", map[string]string{"email": "bad"}, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestAPI_Login_Success(t *testing.T) {
	r, cleanup := setupTestRouter(t)
	defer cleanup()

	doJSON("POST", "/api/auth/register", model.RegisterRequest{
		Email: "loginapi@example.com", Password: "123456", Nickname: "登录API",
	}, r)

	w := doJSON("POST", "/api/auth/login", model.LoginRequest{
		Email: "loginapi@example.com", Password: "123456",
	}, r)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}

	resp := parseResp(t, w)
	loginResp := extractData[model.LoginResponse](t, resp)
	if loginResp.Token == "" {
		t.Error("token 不应为空")
	}
}

func TestAPI_Login_WrongPassword(t *testing.T) {
	r, cleanup := setupTestRouter(t)
	defer cleanup()

	doJSON("POST", "/api/auth/register", model.RegisterRequest{
		Email: "pwapi@example.com", Password: "correct", Nickname: "密码",
	}, r)

	w := doJSON("POST", "/api/auth/login", model.LoginRequest{
		Email: "pwapi@example.com", Password: "wrongpass",
	}, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestAPI_Me_WithToken(t *testing.T) {
	r, cleanup := setupTestRouter(t)
	defer cleanup()

	doJSON("POST", "/api/auth/register", model.RegisterRequest{
		Email: "me@example.com", Password: "123456", Nickname: "Me测试",
	}, r)

	loginW := doJSON("POST", "/api/auth/login", model.LoginRequest{
		Email: "me@example.com", Password: "123456",
	}, r)
	resp := parseResp(t, loginW)
	loginResp := extractData[model.LoginResponse](t, resp)

	w := doWithToken("GET", "/api/auth/me", nil, loginResp.Token, r)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}

	resp = parseResp(t, w)
	if resp.Code != 0 {
		t.Errorf("code = %d, want 0, msg=%s", resp.Code, resp.Msg)
	}
}

func TestAPI_Me_NoToken(t *testing.T) {
	r, cleanup := setupTestRouter(t)
	defer cleanup()

	w := doJSON("GET", "/api/auth/me", nil, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}
