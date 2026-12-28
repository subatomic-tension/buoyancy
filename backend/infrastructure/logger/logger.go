package logger

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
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

	logger := New(io.MultiWriter(file, os.Stderr))
	slog.SetDefault(logger)
	return logger, file.Close, nil
}

func New(output io.Writer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{
		AddSource: true,
		Level:     Level(),
	})).With(slog.String("service", "buoyancy"))
}

func Level() slog.Leveler {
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

func Debug(message string, args ...any) {
	slog.Default().Debug(message, args...)
}

func Info(message string, args ...any) {
	slog.Default().Info(message, args...)
}

func Warn(message string, args ...any) {
	slog.Default().Warn(message, args...)
}

func Error(message string, args ...any) {
	slog.Default().Error(message, args...)
}

func Fallback() *slog.Logger {
	logger := New(os.Stderr)
	slog.SetDefault(logger)
	return logger
}
