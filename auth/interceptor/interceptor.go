package interceptor

import (
	"context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"log/slog"
	"strings"
	pbAuth "studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/MicroServiceNGINX/auth/proto"
)

type AuthInterceptor struct {
	client pbAuth.AuthServiceClient
	*slog.Logger
}

func NewAuthInterceptor(client pbAuth.AuthServiceClient, logger *slog.Logger) *AuthInterceptor {
	return &AuthInterceptor{client, logger}
}

func (i *AuthInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Методы, не требующие аутентификации
		noAuthMethods := map[string]bool{
			"/auth.AuthService/Register":       true,
			"/auth.AuthService/Login":          true,
			"/user.UserService/CreateUser":     true,
			"/user.UserService/GetUserByEmail": true, // Добавляем исключение для этого метода
			"/grpc.health.v1.Health/Check":     true, // Для health checks
		}

		if noAuthMethods[info.FullMethod] {
			return handler(ctx, req)
		}

		// Извлекаем и валидируем токен
		token, err := i.extractToken(ctx)
		if err != nil {
			return nil, err
		}

		// Проверяем токен
		resp, err := i.client.ValidateToken(ctx, &pbAuth.TokenRequest{Token: token})
		if err != nil {
			i.Error("Token validation failed", "error", err)
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}

		if !resp.Valid {
			i.Warn("Invalid token")
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}

		i.Info("Token validated", "user_id", resp.UserId)

		// Модифицируем контекст
		md, _ := metadata.FromIncomingContext(ctx)
		newMD := metadata.Join(md, metadata.Pairs(
			"user_id", resp.UserId,
			"authorization", "Bearer "+token,
		))

		return handler(metadata.NewIncomingContext(ctx, newMD), req)
	}
}

func (i *AuthInterceptor) extractToken(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", status.Error(codes.Unauthenticated, "metadata not found")
	}

	authHeaders := md.Get("authorization")
	if len(authHeaders) == 0 {
		return "", status.Error(codes.Unauthenticated, "authorization header missing")
	}

	return strings.TrimPrefix(authHeaders[0], "Bearer "), nil
}
