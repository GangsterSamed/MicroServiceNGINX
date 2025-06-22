package logger2

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"google.golang.org/grpc"
)

// SetupLogger создает и возвращает логгер, общедоступный для всех слоёв
func SetupLogger(logLevel string, logFormat string) *slog.Logger {
	level := parseLogLevel(logLevel)

	opts := &slog.HandlerOptions{
		Level:     level,
		AddSource: level == slog.LevelDebug,
	}

	var handler slog.Handler
	if logFormat == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	logger := slog.New(handler)

	return logger
}

// GRPCLoggerInterceptor возвращает interceptor для логирования gRPC-запросов
func GRPCLoggerInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
		start := time.Now()
		resp, err = handler(ctx, req)

		logger.Info("gRPC request",
			"method", info.FullMethod,
			"duration", time.Since(start),
			"error", err,
		)

		return resp, err
	}
}

// parseLogLevel парсит уровень логирования из строки
func parseLogLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		// Log warning about invalid level and return default
		fmt.Fprintf(os.Stderr, "Warning: invalid log level '%s', using 'info' as default\n", level)
		return slog.LevelInfo
	}
}
