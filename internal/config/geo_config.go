package config

import (
	"time"
)

type GeoConfig struct {
	// Основные настройки
	Environment       string        `env:"ENV" envDefault:"development"`
	GRPCPort          int           `env:"GRPC_PORT" envDefault:"50051"`
	AuthServiceAddr   string        `env:"AUTH_SERVICE_ADDR" envDefault:"auth1:50051"`
	RedisAddr         string        `env:"REDIS_ADDR" envDefault:"redis:6379"`
	RedisPassword     string        `env:"REDIS_PASSWORD" envDefault:""`
	DadataAPIKey      string        `env:"DADATA_API_KEY,required"`
	DadataSecretKey   string        `env:"DADATA_SECRET_KEY,required"`
	CacheTTL          time.Duration `env:"CACHE_TTL" envDefault:"12h"`
	ShutdownTimeout   time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
	MaxAddressResults int           `env:"MAX_ADDRESS_RESULTS" envDefault:"10"`
	JWTSecret         string        `env:"JWT_SECRET,required"`

	// Настройки логирования
	LogLevel  string `env:"LOG_LEVEL" envDefault:"info"`
	LogFormat string `env:"LOG_FORMAT" envDefault:"json"`
}
