package main

import (
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	Mysql MysqlConfig
	Log   LogConfig
	Auth  AuthConfig
}

type MysqlConfig struct {
	User     string
	Password string
	Host     string
	Port     int
	Database string
}

type LogConfig struct {
	Level string
}

type AuthConfig struct {
	APIKey         string `mapstructure:"api_key"`
	APISecret      string `mapstructure:"api_secret"`
	RequestTimeout int    `mapstructure:"request_timeout"`
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config

	cfg.Mysql.User = viper.GetString("mysql.user")
	cfg.Mysql.Password = viper.GetString("mysql.password")
	cfg.Mysql.Host = viper.GetString("mysql.host")
	cfg.Mysql.Port = viper.GetInt("mysql.port")
	cfg.Mysql.Database = viper.GetString("mysql.database")

	cfg.Log.Level = viper.GetString("log.level")
	if cfg.Log.Level == "" {
		cfg.Log.Level = "INFO"
	}

	cfg.Auth.APIKey = viper.GetString("auth.api_key")
	cfg.Auth.APISecret = viper.GetString("auth.api_secret")
	cfg.Auth.RequestTimeout = viper.GetInt("auth.request_timeout")
	if cfg.Auth.RequestTimeout == 0 {
		cfg.Auth.RequestTimeout = 30
	}

	return &cfg, nil
}
