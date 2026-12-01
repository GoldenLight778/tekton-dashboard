package logger

import (
	"bytes"
	"encoding/json"
	"regexp"
	"testing"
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
