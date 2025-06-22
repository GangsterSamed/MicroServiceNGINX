package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/MicroServiceNGINX/auth/interceptor"
	pbAuth "studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/MicroServiceNGINX/auth/proto"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/MicroServiceNGINX/geo/internal/provider"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/MicroServiceNGINX/geo/internal/service"
	pb "studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/MicroServiceNGINX/geo/proto"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/MicroServiceNGINX/internal/config"
	logger2 "studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/MicroServiceNGINX/internal/logger"
)

func setupGRPCServer(provider provider.GeoProvider, redis *redis.Client, cfg *config.GeoConfig, logger *slog.Logger) (*grpc.Server, *grpc.ClientConn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Проверка соединения с Redis
	if _, err := redis.Ping(context.Background()).Result(); err != nil {
		logger.Error("Redis connection check failed", "error", err)
		os.Exit(1)
	}

	// Подключение к auth-сервису
	authConn, err := grpc.DialContext(
		ctx,
		cfg.AuthServiceAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithTimeout(10*time.Second),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to auth service: %w", err)
	}

	authClient := pbAuth.NewAuthServiceClient(authConn)
	authInterceptor := interceptor.NewAuthInterceptor(authClient, logger)

	// Инициализация слоев
	geoService := service.NewGeoGRPCServer(provider, redis, cfg, logger)

	// Создание gRPC сервера
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			logger2.GRPCLoggerInterceptor(logger),
			authInterceptor.Unary(),
		),
	)
	pb.RegisterGeoServiceServer(grpcServer, geoService)

	return grpcServer, authConn, nil
}

func startGRPCServer(ctx context.Context, server *grpc.Server, port int, logger *slog.Logger) (net.Listener, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, fmt.Errorf("failed to listen on port %d: %w", port, err)
	}

	go func() {
		logger.Info("starting gRPC server", "port", port)
		if err := server.Serve(listener); err != nil {
			logger.Error("gRPC server failed", "error", err)
		}
	}()

	return listener, nil
}
