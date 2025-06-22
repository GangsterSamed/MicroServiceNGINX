package config

import (
	"time"
)

type AuthConfig struct {
	// Основные настройки
	Environment     string        `env:"ENV" envDefault:"development"`
	GRPCPort        int           `env:"GRPC_PORT" envDefault:"50051"`
	UserServiceAddr string        `env:"USER_SERVICE_ADDR" envDefault:"user_backend:50051"`
	JWTSecret       string        `env:"JWT_SECRET,required"`
	JWTExpireHours  int           `env:"JWT_EXPIRE_HOURS" envDefault:"24"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`

	// Настройки логирования
	LogLevel  string `env:"LOG_LEVEL" envDefault:"info"`
	LogFormat string `env:"LOG_FORMAT" envDefault:"json"`
}
