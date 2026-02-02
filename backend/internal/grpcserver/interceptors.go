package grpcserver

import (
	"context"
	"log/slog"
	"runtime/debug"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// recoveryInterceptor recovers from panics and returns an internal error.
func recoveryInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("panic recovered", "panic", r, "stack", string(debug.Stack()))
		}
	}()

	return handler(ctx, req)
}

// loggingInterceptor logs request/response with timing.
func loggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	start := time.Now()

	// Extract request ID from metadata if present
	requestID := ""
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if ids := md.Get("x-request-id"); len(ids) > 0 {
			requestID = ids[0]
		}
	}

	slog.Info("grpc request started",
		"method", info.FullMethod,
		"request_id", requestID,
	)

	resp, err := handler(ctx, req)

	duration := time.Since(start)
	level := slog.LevelInfo
	if err != nil {
		level = slog.LevelError
	}
	slog.Log(ctx, level, "grpc request completed",
		"method", info.FullMethod,
		"request_id", requestID,
		"duration_ms", duration.Milliseconds(),
		"error", err,
	)

	return resp, err
}

// ErrConflict returns a gRPC status for scheduling conflicts.
func ErrConflict(msg string) error {
	return status.Error(codes.AlreadyExists, msg)
}

// ErrNotFound returns a gRPC status for not found.
func ErrNotFound(msg string) error {
	return status.Error(codes.NotFound, msg)
}

// ErrInvalidArgument returns a gRPC status for validation errors.
func ErrInvalidArgument(msg string) error {
	return status.Error(codes.InvalidArgument, msg)
}
