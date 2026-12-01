package logger

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestLoggerTimeFormatMillis(t *testing.T) {
	var buf bytes.Buffer
	l := newWithWriter(&buf, "info", "prod")
	l.Info("test log", "k", "v")

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("expected valid json log, got err=%v raw=%q", err, buf.String())
	}

	ts, ok := entry["time"].(string)
	if !ok {
		t.Fatalf("expected string time field, got %T", entry["time"])
	}

	re := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}(Z|[+-]\d{2}:\d{2})$`)
	if !re.MatchString(ts) {
		t.Fatalf("expected 3-digit millisecond timestamp, got %q", ts)
	}
}

func TestDailyFileWriterRotation(t *testing.T) {
	dir := t.TempDir()
	current := time.Date(2026, 12, 1, 16, 0, 0, 0, time.Local)
	fw := newDailyFileWriter(dir, func() time.Time { return current })
	defer func() {
		if fw.file != nil {
			_ = fw.file.Close()
		}
	}()

	l := newWithWriter(fw, "info", "prod")
	l.Info("day one log")

	dayOneFile := filepath.Join(dir, "server_2026-12-1.log")
	data1, err := os.ReadFile(dayOneFile)
	if err != nil {
		t.Fatalf("expected %s to exist, got err=%v", dayOneFile, err)
	}
	if !strings.Contains(string(data1), "day one log") {
		t.Fatalf("expected day one log in %s, got %q", dayOneFile, string(data1))
	}

	// Advance clock to next day and verify automatic rotation
	current = current.Add(24 * time.Hour)
	l.Info("day two log")

	dayTwoFile := filepath.Join(dir, "server_2026-12-2.log")
	data2, err := os.ReadFile(dayTwoFile)
	if err != nil {
		t.Fatalf("expected %s to exist after rotation, got err=%v", dayTwoFile, err)
	}
	if !strings.Contains(string(data2), "day two log") {
		t.Fatalf("expected day two log in %s, got %q", dayTwoFile, string(data2))
	}
}
