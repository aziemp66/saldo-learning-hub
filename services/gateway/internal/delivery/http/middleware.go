package http

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc/metadata"

	"github.com/aziemp66/saldo-learning-hub/pkg/logger"
)

const (
	headerRequestID = "X-Request-ID"
	mdRequestIDKey  = "x-request-id"
)

// RequestID ensures every request has a correlation id, echoes it on the
// response, and stores it for downstream propagation to gRPC.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader(headerRequestID)
		if rid == "" {
			rid = uuid.NewString()
		}
		c.Set(mdRequestIDKey, rid)
		c.Header(headerRequestID, rid)
		c.Next()
	}
}

// AccessLog binds a request-scoped logger and logs one line per request.
func AccessLog(base *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		rid, _ := c.Get(mdRequestIDKey)
		ridStr, _ := rid.(string)

		reqLog := base.With(zap.String("request_id", ridStr))
		c.Request = c.Request.WithContext(logger.Into(c.Request.Context(), reqLog))

		c.Next()

		reqLog.Info("http_request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
		)
	}
}

// Recovery converts panics into a 500 instead of crashing the process.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.FromContext(c.Request.Context()).Error("panic recovered", zap.Any("panic", rec))
				c.AbortWithStatusJSON(500, errorResponse{Code: "internal", Message: "internal error"})
			}
		}()
		c.Next()
	}
}

// Auth is a PASS-THROUGH stub. Real authentication (JWT/OIDC) is a later phase;
// for now it simply lets every request through so the wiring is in place.
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}

// outgoingContext returns a context carrying the request id as gRPC metadata so
// the correlation id propagates from the HTTP edge into the service mesh.
func outgoingContext(c *gin.Context) context.Context {
	base := c.Request.Context()
	rid, _ := c.Get(mdRequestIDKey)
	if ridStr, ok := rid.(string); ok && ridStr != "" {
		return metadata.AppendToOutgoingContext(base, mdRequestIDKey, ridStr)
	}
	return base
}
