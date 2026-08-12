// Package logger provides structured logging abstractions and implementations.
package logger

import (
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
)

// Logger defines the structured logging interface.
type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
	With(args ...any) Logger
}

// global singleton instance
var (
	globalLogger Logger
	globalMutex  sync.RWMutex
)

// slogLogger wraps *slog.Logger to satisfy Logger.
type slogLogger struct {
	logger *slog.Logger
}

func (s *slogLogger) Debug(msg string, args ...any) {
	s.logger.Debug(msg, args...)
}

func (s *slogLogger) Info(msg string, args ...any) {
	s.logger.Info(msg, args...)
}

func (s *slogLogger) Warn(msg string, args ...any) {
	s.logger.Warn(msg, args...)
}

func (s *slogLogger) Error(msg string, args ...any) {
	s.logger.Error(msg, args...)
}

func (s *slogLogger) With(args ...any) Logger {
	return &slogLogger{logger: s.logger.With(args...)}
}

// New returns a JSON slog-backed logger on stdout with the given level name
// (debug, info, warn, error). Unknown levels fall back to info.
func New(level string) Logger {
	var lvl slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	return &slogLogger{
		logger: slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})),
	}
}

// NewSlogLogger wraps an existing *slog.Logger.
func NewSlogLogger(l *slog.Logger) Logger {
	if l == nil {
		return NewNop()
	}
	return &slogLogger{logger: l}
}

// NewNop returns a no-op logger that discards all log entries.
func NewNop() Logger {
	return &slogLogger{
		logger: slog.New(slog.NewJSONHandler(io.Discard, nil)),
	}
}

// SetGlobal sets the global singleton logger instance.
// Thread-safe. Call this once during application initialization.
func SetGlobal(l Logger) {
	globalMutex.Lock()
	defer globalMutex.Unlock()
	globalLogger = l
}

// GetGlobal returns the current global logger instance.
// Thread-safe. Returns a no-op logger if none has been set.
func GetGlobal() Logger {
	globalMutex.RLock()
	defer globalMutex.RUnlock()
	if globalLogger == nil {
		return NewNop()
	}
	return globalLogger
}

// InitGlobal initializes the global logger with the given level name.
// Convenience function that combines New() and SetGlobal().
func InitGlobal(level string) {
	SetGlobal(New(level))
}

// Package-level convenience functions that use the global singleton.
// These allow calling logger.Info() directly from any package.

// Debug logs a debug message using the global logger.
func Debug(msg string, args ...any) {
	GetGlobal().Debug(msg, args...)
}

// Info logs an info message using the global logger.
func Info(msg string, args ...any) {
	GetGlobal().Info(msg, args...)
}

// Warn logs a warning message using the global logger.
func Warn(msg string, args ...any) {
	GetGlobal().Warn(msg, args...)
}

// Error logs an error message using the global logger.
func Error(msg string, args ...any) {
	GetGlobal().Error(msg, args...)
}

// With returns a new logger with additional context using the global logger.
func With(args ...any) Logger {
	return GetGlobal().With(args...)
}
