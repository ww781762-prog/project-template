package data

import (
	"fmt"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"go-backend/internal/pkg/config"
)

// Data 统一管理所有数据源连接
type Data struct {
	DB    *gorm.DB
	Redis *redis.Client
}

// NewData 初始化数据源，返回清理函数用于优雅退出时释放连接
func NewData(cfg *config.Config, logger *zap.Logger) (*Data, func(), error) {
	db, err := newDB(cfg)
	if err != nil {
		return nil, nil, fmt.Errorf("connect database: %w", err)
	}

	rdb, err := newRedis(cfg)
	if err != nil {
		return nil, nil, fmt.Errorf("connect redis: %w", err)
	}

	cleanup := func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
		_ = rdb.Close()
		logger.Info("data connections closed")
	}

	return &Data{DB: db, Redis: rdb}, cleanup, nil
}

func newDB(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(cfg.Database.DSN()), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(cfg.Database.ConnMaxLifetime)

	return db, nil
}

func newRedis(cfg *config.Config) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr(),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
		PoolSize: cfg.Redis.PoolSize,
	})

	return rdb, nil
}
