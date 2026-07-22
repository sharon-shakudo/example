// Package logging provides minimal structured JSON logging to stdout.
//
// P5a: replaces ad-hoc log.Printf calls with structured JSON output so logs
// are machine-parseable for observability tooling (guide-lines §15).
//
// Design decisions:
//   - D9: no silent fallbacks; log writer errors are ignored only because
//     stdout writes rarely fail and we cannot log about logging failures.
//   - D10: kept under 500 lines; no external dependencies.
package logging

import (
	"encoding/json"
	"io"
	"os"
	"sync"
	"time"
)

// Logger writes structured JSON log entries to an io.Writer (default: stdout).
type Logger struct {
	mu    sync.Mutex
	w     io.Writer
	level Level
}

// Level controls log severity filtering.
type Level int

const (
	LevelInfo Level = iota
	LevelError
)

// New creates a Logger writing to stdout at the given level.
func New(level Level) *Logger {
	return &Logger{w: os.Stdout, level: level}
}

// entry is the JSON structure for a single log line.
type entry struct {
	Timestamp string `json:"ts"`
	Level     string `json:"level"`
	Msg       string `json:"msg"`
	Fields    map[string]any `json:"fields,omitempty"`
}

// Info writes an info-level log entry with optional key-value fields.
func (l *Logger) Info(msg string, fields map[string]any) {
	if l.level > LevelInfo {
		return
	}
	l.write("info", msg, fields)
}

// Error writes an error-level log entry with optional key-value fields.
func (l *Logger) Error(msg string, fields map[string]any) {
	l.write("error", msg, fields)
}

// write serializes a log entry as a single JSON object to the writer.
func (l *Logger) write(level, msg string, fields map[string]any) {
	e := entry{
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Level:     level,
		Msg:       msg,
		Fields:    fields,
	}
	data, err := json.Marshal(e)
	if err != nil {
		return // cannot JSON-encode; drop silently (D9 caveat)
	}
	l.mu.Lock()
	_, _ = l.w.Write(data)
	_, _ = l.w.Write([]byte("\n"))
	l.mu.Unlock()
}
