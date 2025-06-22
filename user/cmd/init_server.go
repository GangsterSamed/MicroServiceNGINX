package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/MicroServiceNGINX/auth/interceptor"
	pbAuth "studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/MicroServiceNGINX/auth/proto"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/MicroServiceNGINX/internal/config"
	logger2 "studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/MicroServiceNGINX/internal/logger"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/MicroServiceNGINX/user/internal/repository"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/MicroServiceNGINX/user/internal/service"
	pb "studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/MicroServiceNGINX/user/proto"
)

// Создание grpc сервера
func setupGRPCServer(db *sql.DB, cfg *config.UserConfig, logger *slog.Logger) (*grpc.Server, *grpc.ClientConn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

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
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userGRPCServer := service.NewUserServer(userService)

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			logger2.GRPCLoggerInterceptor(logger),
			authInterceptor.Unary(),
		),
	)
	pb.RegisterUserServiceServer(grpcServer, userGRPCServer)

	return grpcServer, authConn, nil
}

// Запуск grpc сервера
func startGRPCServer(server *grpc.Server, port int, logger *slog.Logger) (net.Listener, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, fmt.Errorf("failed to listen on port %d: %w", port, err)
	}

	go func() {
		logger.Info("Starting gRPC server", "port", port)
		if err := server.Serve(listener); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			logger.Error("gRPC server failed", "error", err)
		}
	}()

	return listener, nil
}
