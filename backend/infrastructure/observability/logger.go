package observability

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"
)

func Init() (*slog.Logger, func() error, error) {
	if err := os.MkdirAll("logs", 0o750); err != nil {
		return nil, nil, err
	}

	path := filepath.Join("logs", "buoyancy-"+time.Now().Format("2006-01-02")+".log")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)

	if err != nil {
		return nil, nil, err
	}

	logger := newLogger(io.MultiWriter(file, os.Stderr))
	slog.SetDefault(logger)
	return logger, file.Close, nil
}

func newLogger(output io.Writer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{
		AddSource: true,
		Level:     configuredLogLevel(),
	})).With(slog.String("service", "buoyancy"))
}

func configuredLogLevel() slog.Leveler {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("LOG_LEVEL"))) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func LogError(logger *slog.Logger, message string, err error) {
	if err == nil {
		return
	}

	logger.LogAttrs(context.Background(), slog.LevelError, message,
		slog.Any("error", err),
		slog.String("stack", string(debug.Stack())),
	)
}

func FallbackLogger() *slog.Logger {
	logger := newLogger(os.Stderr)
	slog.SetDefault(logger)
	return logger
}
