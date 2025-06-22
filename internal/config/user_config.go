package config

import (
	"time"
)

type UserConfig struct {
	// Основные настройки
	Environment     string        `env:"ENV" envDefault:"development"`
	GRPCPort        int           `env:"GRPC_PORT" envDefault:"50051"`
	DBHost          string        `env:"DB_HOST" envDefault:"db"` // Изменено на db (имя сервиса в docker-compose)
	AuthServiceAddr string        `env:"AUTH_SERVICE_ADDR" envDefault:"auth1:50051"`
	DBPort          string        `env:"DB_PORT" envDefault:"5432"`
	DBUser          string        `env:"DB_USER" envDefault:"user"`
	DBPassword      string        `env:"DB_PASSWORD" envDefault:"password"`
	DBName          string        `env:"DB_NAME" envDefault:"users"`
	DBSSLMode       string        `env:"DB_SSLMODE" envDefault:"disable"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
	JWTSecret       string        `env:"JWT_SECRET,required"`

	// Настройки логирования
	LogLevel  string `env:"LOG_LEVEL" envDefault:"info"`
	LogFormat string `env:"LOG_FORMAT" envDefault:"json"`
}
