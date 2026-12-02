package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/go-logr/logr"
	"k8s.io/klog/v2"
)

const (
	timeFormatMillis = "2006-01-02T15:04:05.000Z07:00"
	dateFormatFile   = "2006-1-2"
	defaultLogDir    = "logs"
)

type dailyFileWriter struct {
	mu          sync.Mutex
	dir         string
	nowFn       func() time.Time
	currentDate string
	file        *os.File
}

func newDailyFileWriter(dir string, nowFn func() time.Time) *dailyFileWriter {
	if nowFn == nil {
		nowFn = time.Now
	}
	return &dailyFileWriter{
		dir:   dir,
		nowFn: nowFn,
	}
}

func (w *dailyFileWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	today := w.nowFn().Format(dateFormatFile)
	if w.file == nil || w.currentDate != today {
		if err := os.MkdirAll(w.dir, 0755); err != nil {
			return 0, err
		}
		if w.file != nil {
			_ = w.file.Close()
			w.file = nil
		}
		filename := filepath.Join(w.dir, fmt.Sprintf("server_%s.log", today))
		f, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return 0, err
		}
		w.file = f
		w.currentDate = today
	}

	return w.file.Write(p)
}

// New creates a structured *slog.Logger configured by log level and environment.
// It outputs JSON structured logs to both stdout and daily-rotated files in logs/ (server_YYYY-M-D.log),
// and sets the created logger as the default for both slog and klog.
func New(level, env string) *slog.Logger {
	fw := newDailyFileWriter(defaultLogDir, time.Now)
	l := newWithWriter(io.MultiWriter(os.Stdout, fw), level, env)
	slog.SetDefault(l)
	klog.SetLogger(logr.FromSlogHandler(l.Handler()))
	return l
}

func newWithWriter(w io.Writer, level, env string) *slog.Logger {
	var lvl slog.Level
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn", "warning":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level:     lvl,
		AddSource: lvl == slog.LevelDebug,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && a.Key == slog.TimeKey {
				if t, ok := a.Value.Any().(time.Time); ok {
					a.Value = slog.StringValue(t.Format(timeFormatMillis))
				}
			}
			return a
		},
	}

	var handler slog.Handler
	if strings.EqualFold(strings.TrimSpace(env), "text") {
		handler = slog.NewTextHandler(w, opts)
	} else {
		handler = slog.NewJSONHandler(w, opts)
	}

	l := slog.New(handler)
	slog.SetDefault(l)
	return l
}

// Nop returns a no-op *slog.Logger for unit tests.
func Nop() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
