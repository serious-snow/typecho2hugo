package main

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	cfg := ParseConfig()

	if cfg.DSN == "" || cfg.DBType == "" {
		fmt.Println("用法: typecho2hugo --dsn <数据库连接串> --db-type <数据库类型> [选项]")
		fmt.Println()
		fmt.Println("必填参数:")
		fmt.Println("  --dsn          数据库连接串")
		fmt.Println("  --db-type      数据库类型: mysql, sqlite, postgres")
		fmt.Println()
		fmt.Println("DSN 示例:")
		fmt.Println("  MySQL:       user:pass@tcp(host:port)/dbname?charset=utf8mb4")
		fmt.Println("  SQLite:      typecho.db")
		fmt.Println("  PostgreSQL:  host=localhost port=5432 user=postgres password=pass dbname=typecho sslmode=disable")
		fmt.Println()
		fmt.Println("可选参数:")
		fmt.Println("  --output       Hugo 输出目录 (默认 ./output)")
		fmt.Println("  --base-url     Typecho 站点基础 URL (如 https://example.com)")
		fmt.Println("  --download-external  是否下载外部图片 (默认 false)")
		fmt.Println("  --title-to-slug      将标题转换为 slug (替换纯数字 slug)")
		os.Exit(1)
	}

	// 连接数据库
	db, err := connectDB(cfg.DSN, cfg.DBType)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	// 执行迁移
	migrator := NewMigrator(db, cfg)
	if err := migrator.Run(); err != nil {
		log.Fatalf("迁移失败: %v", err)
	}

	fmt.Println("迁移完成!")
}

// connectDB 根据 dbType 连接数据库
func connectDB(dsn string, dbType string) (*gorm.DB, error) {
	var dialector gorm.Dialector

	switch dbType {
	case "mysql":
		dialector = mysql.Open(dsn)
	case "sqlite":
		dialector = sqlite.Open(dsn)
	case "postgres":
		dialector = postgres.Open(dsn)
	default:
		return nil, fmt.Errorf("不支持的数据库类型: %s，支持 mysql, sqlite, postgres", dbType)
	}

	return gorm.Open(dialector, &gorm.Config{})
}
