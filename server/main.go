package main

import (
	"log"

	"aikp-trpg/server/config"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	cfg := config.Load()

	db, err := config.OpenWithEnsure(cfg.DBDSN, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	log.Println("数据库连接成功")

	enter := NewEnter(db, cfg)
	log.Printf("服务启动于 http://localhost:%s", cfg.ServerPort)
	if err := enter.Run(); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
