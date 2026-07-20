package service

import (
	"testing"

	"aikp-trpg/server/config"
	"aikp-trpg/server/model"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 连接测试库，自动建表，返回 service 和 cleanup 函数。
func setupTestDB(t *testing.T) (*AuthService, func()) {
	t.Helper()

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

	cfg := &config.Config{
		JWTSecret: "test-secret",
		JWTExpire: 72,
	}

	svc := NewAuthService(db, cfg)

	cleanup := func() {
		// 清空 users 表，保留表结构
		db.Exec("DELETE FROM users")
	}

	return svc, cleanup
}

func TestRegister_Success(t *testing.T) {
	svc, cleanup := setupTestDB(t)
	defer cleanup()

	user, err := svc.Register(&model.RegisterRequest{
		Email:    "test@example.com",
		Password: "123456",
		Nickname: "测试",
	})
	if err != nil {
		t.Fatalf("注册失败: %v", err)
	}
	if user.ID == 0 {
		t.Error("用户 ID 不应为 0")
	}
	if user.Email != "test@example.com" {
		t.Errorf("email = %q, want %q", user.Email, "test@example.com")
	}
	if user.Nickname != "测试" {
		t.Errorf("nickname = %q, want %q", user.Nickname, "测试")
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	svc, cleanup := setupTestDB(t)
	defer cleanup()

	svc.Register(&model.RegisterRequest{
		Email: "dup@example.com", Password: "123456", Nickname: "A",
	})

	_, err := svc.Register(&model.RegisterRequest{
		Email: "dup@example.com", Password: "123456", Nickname: "B",
	})
	if err == nil {
		t.Error("重复邮箱应返回错误")
	}
}

func TestLogin_Success(t *testing.T) {
	svc, cleanup := setupTestDB(t)
	defer cleanup()

	svc.Register(&model.RegisterRequest{
		Email: "login@example.com", Password: "mypassword", Nickname: "登录测试",
	})

	resp, err := svc.Login(&model.LoginRequest{
		Email: "login@example.com", Password: "mypassword",
	})
	if err != nil {
		t.Fatalf("登录失败: %v", err)
	}
	if resp.Token == "" {
		t.Error("Token 不应为空")
	}
	if resp.User.Email != "login@example.com" {
		t.Errorf("email = %q, want %q", resp.User.Email, "login@example.com")
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	svc, cleanup := setupTestDB(t)
	defer cleanup()

	svc.Register(&model.RegisterRequest{
		Email: "pw@example.com", Password: "correct", Nickname: "密码测试",
	})

	_, err := svc.Login(&model.LoginRequest{
		Email: "pw@example.com", Password: "wrong",
	})
	if err == nil {
		t.Error("错误密码应返回错误")
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	svc, cleanup := setupTestDB(t)
	defer cleanup()

	_, err := svc.Login(&model.LoginRequest{
		Email: "nobody@example.com", Password: "xxx",
	})
	if err == nil {
		t.Error("不存在的用户应返回错误")
	}
}

func TestGetProfile_Success(t *testing.T) {
	svc, cleanup := setupTestDB(t)
	defer cleanup()

	created, _ := svc.Register(&model.RegisterRequest{
		Email: "profile@example.com", Password: "123456", Nickname: "档案",
	})

	info, err := svc.GetProfile(created.ID)
	if err != nil {
		t.Fatalf("获取用户失败: %v", err)
	}
	if info.ID != created.ID {
		t.Errorf("ID = %d, want %d", info.ID, created.ID)
	}
}

func TestGetProfile_NotFound(t *testing.T) {
	svc, cleanup := setupTestDB(t)
	defer cleanup()

	_, err := svc.GetProfile(99999)
	if err == nil {
		t.Error("不存在的用户 ID 应返回错误")
	}
}

func TestLogin_ReturnsValidJWT(t *testing.T) {
	svc, cleanup := setupTestDB(t)
	defer cleanup()

	svc.Register(&model.RegisterRequest{
		Email: "jwt@example.com", Password: "123456", Nickname: "JWT测试",
	})

	resp, err := svc.Login(&model.LoginRequest{
		Email: "jwt@example.com", Password: "123456",
	})
	if err != nil {
		t.Fatalf("登录失败: %v", err)
	}

	// 验证 token 可解析
	token, err := jwt.Parse(resp.Token, func(t *jwt.Token) (interface{}, error) {
		return []byte("test-secret"), nil
	})
	if err != nil {
		t.Fatalf("JWT 解析失败: %v", err)
	}
	if !token.Valid {
		t.Error("JWT 应有效")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatal("claims 解析失败")
	}
	if claims["email"] != "jwt@example.com" {
		t.Errorf("claims.email = %q, want %q", claims["email"], "jwt@example.com")
	}
}
