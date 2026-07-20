package config

import (
	"fmt"
	"log"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// EnsureDatabase 解析 DSN 中的库名，若不存在则自动创建。
// DSN 格式: user:pass@tcp(host:port)/dbname?params
func EnsureDatabase(dsn string) {
	dbName := extractDBName(dsn)
	dsnNoDB := removeDBFromDSN(dsn)

	db, err := gorm.Open(mysql.Open(dsnNoDB), &gorm.Config{})
	if err != nil {
		log.Printf("[WARN] 无法连接 MySQL 检查/创建数据库: %v", err)
		return
	}

	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	var count int
	db.Raw("SELECT COUNT(*) FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?", dbName).Scan(&count)
	if count == 0 {
		db.Exec(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", dbName))
		log.Printf("数据库 %s 已自动创建", dbName)
	} else {
		log.Printf("数据库 %s 已存在，跳过创建", dbName)
	}
}

// OpenWithEnsure 先确保数据库存在，再连接目标库。
func OpenWithEnsure(dsn string, cfg *gorm.Config) (*gorm.DB, error) {
	EnsureDatabase(dsn)
	return gorm.Open(mysql.Open(dsn), cfg)
}

// 从 DSN 中提取数据库名
func extractDBName(dsn string) string {
	// user:pass@tcp(host:port)/dbname?params
	start := strings.Index(dsn, ")/")
	if start == -1 {
		return ""
	}
	start += 2
	end := strings.IndexByte(dsn[start:], '?')
	if end == -1 {
		return dsn[start:]
	}
	return dsn[start : start+end]
}

// 去掉 DSN 中的数据库名，用于连接 MySQL 执行建库语句
// "u:p@tcp(h:p)/db?params" → "u:p@tcp(h:p)/?params"
func removeDBFromDSN(dsn string) string {
	idx := strings.Index(dsn, ")/")
	if idx == -1 {
		return dsn
	}
	idx += 2 // 跳过 ")/"，idx 现在指向 dbname 的第一个字符

	q := strings.IndexByte(dsn[idx:], '?')
	if q == -1 {
		// 无参数: 保留 "/"
		return dsn[:idx]
	}
	// 保留 "/"，接上参数部分
	return dsn[:idx] + dsn[idx+q:]
}
