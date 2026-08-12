package logger_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/pkg/logger"
)

func TestLoggerLevelsAndOutput(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})
	slogInstance := slog.New(handler)

	l := logger.NewSlogLogger(slogInstance)

	l.Debug("debug message", "key1", "val1")
	l.Info("info message", "key2", "val2")
	l.Warn("warn message", "key3", "val3")
	l.Error("error message", "key4", "val4")

	lines := bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))
	if len(lines) != 4 {
		t.Fatalf("expected 4 log lines, got %d", len(lines))
	}

	var entry map[string]any
	if err := json.Unmarshal(lines[0], &entry); err != nil {
		t.Fatalf("failed to parse log json: %v", err)
	}
	if entry["msg"] != "debug message" || entry["key1"] != "val1" {
		t.Errorf("unexpected debug log entry: %v", entry)
	}
}

func TestLoggerWith(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})
	l := logger.NewSlogLogger(slog.New(handler)).With("service", "test")

	l.Info("test message", "foo", "bar")

	var entry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &entry); err != nil {
		t.Fatalf("failed to parse log json: %v", err)
	}
	if entry["service"] != "test" || entry["foo"] != "bar" {
		t.Errorf("expected contextual fields in log entry, got: %v", entry)
	}
}

func TestNewConstructors(t *testing.T) {
	levels := []string{"debug", "info", "warn", "error", "unknown"}
	for _, lvl := range levels {
		l := logger.New(lvl)
		if l == nil {
			t.Errorf("expected logger for level %q, got nil", lvl)
		}
	}

	nop := logger.NewNop()
	if nop == nil {
		t.Fatal("expected non-nil nop logger")
	}
	// should not panic
	nop.Info("should be discarded", "k", "v")

	nilSlog := logger.NewSlogLogger(nil)
	if nilSlog == nil {
		t.Fatal("expected non-nil logger from nil slog")
	}
	nilSlog.Info("should discard safely")
}
