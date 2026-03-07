package main

import (
	"fmt"
	"my-app/logger"
	"my-app/middleware"
	"my-app/models"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	DB           *gorm.DB
	LoadedConfig *Config
)

func init() {
	cfg, err := LoadConfig()
	if err != nil {
		panic(fmt.Sprintf("加载配置文件错误: %v", err))
	}
	LoadedConfig = cfg

	logger.InitLogger(cfg.Log.Level)
	defer logger.Sync()

	time.Local = time.UTC

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=UTC",
		cfg.Mysql.User, cfg.Mysql.Password, cfg.Mysql.Host, cfg.Mysql.Port, cfg.Mysql.Database)
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Fatal(err.Error())
	}
	logger.Info("MySQL 数据库连接成功")

	err = DB.AutoMigrate(
		&models.Example{},
	)
	if err != nil {
		logger.Fatalf("数据库迁移错误: %v", err)
	}
	logger.Info("数据库表迁移完成")
}

func main() {
	if LoadedConfig == nil {
		logger.Fatal("配置未加载")
	}

	middleware.InitAuthConfig(
		LoadedConfig.Auth.APIKey,
		LoadedConfig.Auth.APISecret,
		LoadedConfig.Auth.RequestTimeout,
	)

	router := SetupRoutes()
	logger.Info("服务启动，监听 8080 端口")
	if err := router.Run(":8080"); err != nil {
		logger.Fatal(err.Error())
	}
}
