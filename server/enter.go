package main

import (
	"log"

	v1 "aikp-trpg/server/api/v1"
	"aikp-trpg/server/config"
	"aikp-trpg/server/model"
	"aikp-trpg/server/router"
	"aikp-trpg/server/service"

	"gorm.io/gorm"
)

// Enter 聚合所有依赖，作为 Router -> API -> Service -> Model 的组合入口。
type Enter struct {
	DB          *gorm.DB
	Cfg         *config.Config
	RouterGroup *router.RouterGroup
}

func NewEnter(db *gorm.DB, cfg *config.Config) *Enter {
	if err := db.AutoMigrate(&model.User{}); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}
	log.Println("数据库迁移完成")

	authService := service.NewAuthService(db, cfg)
	authAPI := v1.NewAuthAPI(authService)

	rg := &router.RouterGroup{
		AuthAPI: authAPI,
		Cfg:     cfg,
	}

	return &Enter{
		DB:          db,
		Cfg:         cfg,
		RouterGroup: rg,
	}
}

func (e *Enter) Run() error {
	r := e.RouterGroup.Setup()
	addr := ":" + e.Cfg.ServerPort
	return r.Run(addr)
}
