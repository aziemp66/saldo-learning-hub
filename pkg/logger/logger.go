// Package logger builds a production zap.Logger (optionally tee'd to a rotated
// file via lumberjack) and threads a request-scoped logger through context.
package logger

import (
	"context"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Config controls the logger's level, encoding and optional file rotation.
type Config struct {
	Level      string `mapstructure:"LEVEL"`     // "debug" | "info" | "warn" | "error"
	Format     string `mapstructure:"FORMAT"`    // "json" | "console"
	FilePath   string `mapstructure:"FILE_PATH"` // if set, logs are ALSO written here with rotation
	MaxSizeMB  int    `mapstructure:"MAX_SIZE_MB"`
	MaxBackups int    `mapstructure:"MAX_BACKUPS"`
	MaxAgeDays int    `mapstructure:"MAX_AGE_DAYS"`
	Compress   bool   `mapstructure:"COMPRESS"`
}

// New builds a production zap.Logger writing to stdout, plus a rotated file when
// Config.FilePath is set.
func New(cfg Config) (*zap.Logger, error) {
	if cfg.Level == "" {
		cfg.Level = "info"
	}
	level, err := zapcore.ParseLevel(cfg.Level)
	if err != nil {
		return nil, err
	}

	encCfg := zap.NewProductionEncoderConfig()
	encCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	var encoder zapcore.Encoder
	if cfg.Format == "console" {
		encoder = zapcore.NewConsoleEncoder(encCfg)
	} else {
		encoder = zapcore.NewJSONEncoder(encCfg)
	}

	syncers := []zapcore.WriteSyncer{zapcore.AddSync(os.Stdout)}
	if cfg.FilePath != "" {
		syncers = append(syncers, zapcore.AddSync(&lumberjack.Logger{
			Filename:   cfg.FilePath,
			MaxSize:    cfg.MaxSizeMB,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAgeDays,
			Compress:   cfg.Compress,
		}))
	}

	core := zapcore.NewCore(encoder, zapcore.NewMultiWriteSyncer(syncers...), level)
	return zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel)), nil
}

// --- context propagation: one request-scoped logger threaded everywhere ---

type ctxKey struct{}

// Into returns a context carrying the given request-scoped logger.
func Into(ctx context.Context, l *zap.Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

// FromContext returns the request logger, or the global if none is set.
func FromContext(ctx context.Context) *zap.Logger {
	if l, ok := ctx.Value(ctxKey{}).(*zap.Logger); ok && l != nil {
		return l
	}
	return zap.L()
}
