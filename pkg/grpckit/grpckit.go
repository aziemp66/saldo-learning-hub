// Package grpckit holds shared gRPC server interceptors: request-id propagation,
// structured access logging, and panic recovery.
package grpckit

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/aziemp66/saldo-learning-hub/pkg/logger"
)

const requestIDKey = "x-request-id"

// UnaryInterceptors returns the standard server-side interceptor chain.
func UnaryInterceptors(base *zap.Logger) grpc.ServerOption {
	return grpc.ChainUnaryInterceptor(
		requestIDInterceptor(),
		loggingInterceptor(base),
		recoveryInterceptor(),
	)
}

// requestIDInterceptor ensures every call carries a correlation id in context.
func requestIDInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		rid := ""
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			if v := md.Get(requestIDKey); len(v) > 0 {
				rid = v[0]
			}
		}
		if rid == "" {
			rid = uuid.NewString()
		}
		ctx = context.WithValue(ctx, ctxRequestID{}, rid)
		return handler(ctx, req)
	}
}

type ctxRequestID struct{}

// RequestID returns the correlation id stored on the context, if any.
func RequestID(ctx context.Context) string {
	if v, ok := ctx.Value(ctxRequestID{}).(string); ok {
		return v
	}
	return ""
}

// loggingInterceptor binds a request-scoped logger and logs one line per call.
func loggingInterceptor(base *zap.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		reqLog := base.With(zap.String("request_id", RequestID(ctx)), zap.String("method", info.FullMethod))
		ctx = logger.Into(ctx, reqLog)

		resp, err := handler(ctx, req)

		code := status.Code(err)
		fields := []zap.Field{zap.String("code", code.String()), zap.Duration("latency", time.Since(start))}
		if err != nil && code == codes.Internal {
			reqLog.Error("grpc_request", append(fields, zap.Error(err))...)
		} else {
			reqLog.Info("grpc_request", fields...)
		}
		return resp, err
	}
}

// recoveryInterceptor converts panics into Internal errors instead of crashing.
func recoveryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.FromContext(ctx).Error("panic recovered", zap.Any("panic", rec))
				err = status.Error(codes.Internal, "internal error")
			}
		}()
		return handler(ctx, req)
	}
}
