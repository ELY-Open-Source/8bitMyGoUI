package shop_test

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
)

// open shows view on a fake clock.
func open(t *testing.T, w, h float32, view func()) *uitest.Window {
	t.Helper()
	return uitest.Open(t, w, h, uitest.Options{}, view)
}

// logged runs fn with the debug log captured.
func logged(fn func()) string {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(old)
	fn()
	return buf.String()
}
