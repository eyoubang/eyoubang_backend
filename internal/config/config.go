package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	AppPort               int    `mapstructure:"APP_PORT"`
	AppName               string `mapstructure:"APP_NAME"`
	JWTSecret             string `mapstructure:"JWT_SECRET"`
	MySQLDSN              string `mapstructure:"MYSQL_DSN"`
	RedisAddr             string `mapstructure:"REDIS_ADDR"`
	RedisPass             string `mapstructure:"REDIS_PASS"`
	RedisDB               int    `mapstructure:"REDIS_DB"`
	RabbitMQURL           string `mapstructure:"RABBITMQ_URL"`
	UploadDir             string `mapstructure:"UPLOAD_DIR"`
	OrderTimeout          string `mapstructure:"ORDER_TIMEOUT_CRON"`
	PaymentCallbackSecret string `mapstructure:"PAYMENT_CALLBACK_SECRET"`
}

func Load() (*Config, error) {
	v := viper.New()
	v.SetConfigName(".env")
	v.SetConfigType("env")
	v.AddConfigPath(".")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	v.SetDefault("APP_PORT", 8080)
	v.SetDefault("APP_NAME", "errands-backend")
	v.SetDefault("JWT_SECRET", "change-me")
	v.SetDefault("MYSQL_DSN", "root:root@tcp(127.0.0.1:3306)/errands?charset=utf8mb4&parseTime=True&loc=Local")
	v.SetDefault("REDIS_ADDR", "127.0.0.1:6379")
	v.SetDefault("REDIS_PASS", "")
	v.SetDefault("REDIS_DB", 0)
	v.SetDefault("RABBITMQ_URL", "")
	v.SetDefault("UPLOAD_DIR", "./uploads")
	v.SetDefault("ORDER_TIMEOUT_CRON", "@every 1m")
	v.SetDefault("PAYMENT_CALLBACK_SECRET", "change-callback-secret")

	_ = v.ReadInConfig()

	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("load config failed: %w", err)
	}
	return cfg, nil
}
