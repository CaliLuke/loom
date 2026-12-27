package pulse

import (
	"context"
	"fmt"
	"iter"
	stdlog "log"

	cluelog "github.com/CaliLuke/loom/clue/log"
)

type (
	// Interface used by pulse to write log entries.
	Logger interface {
		// EnableDebug turns on debug logging.
		EnableDebug()
		// WithPrefix returns a logger that prefixes all log entries with the
		// given key-value pairs.
		WithPrefix(kvs ...any) Logger
		// Debug logs a debug message.
		Debug(msg string, kvs ...any)
		// Info logs an info message.
		Info(msg string, kvs ...any)
		// Error logs an error message.
		Error(err error, kvs ...any)
	}

	// noopLogger is a no-op logger.
	noopLogger struct{}

	// stdLogger is a Go standard library logger adapter.
	stdLogger struct {
		debugEnabled bool
		prefix       string
		logger       *stdlog.Logger
	}

	// clueLogger is a clue logger adapter.
	clueLogger struct {
		logContext context.Context
	}
)

var (
	_ Logger = (*noopLogger)(nil)
	_ Logger = (*stdLogger)(nil)
	_ Logger = (*clueLogger)(nil)
)

// NoopLogger returns a no-op logger.
func NoopLogger() Logger {
	return &noopLogger{}
}

// StdLogger adapts a Go standard library logger to a pulse logger.
func StdLogger(logger *stdlog.Logger) Logger {
	return &stdLogger{logger: logger}
}

// ClueLogger adapts a clue logger to a pulse logger.
func ClueLogger(logCtx context.Context) Logger {
	cluelog.MustContainLogger(logCtx)
	return &clueLogger{logCtx}
}

func (l *noopLogger) EnableDebug()               {}
func (l *noopLogger) WithPrefix(_ ...any) Logger { return l }
func (l *noopLogger) Debug(_ string, _ ...any)   {}
func (l *noopLogger) Info(_ string, _ ...any)    {}
func (l *noopLogger) Error(_ error, _ ...any)    {}

func (l *stdLogger) EnableDebug() {
	l.debugEnabled = true
}

func (l *stdLogger) WithPrefix(kvs ...any) Logger {
	return &stdLogger{
		debugEnabled: l.debugEnabled,
		prefix:       l.prefix + format(kvs),
		logger:       l.logger,
	}
}

func (l *stdLogger) Debug(msg string, kvs ...any) {
	if l.debugEnabled {
		l.logger.Print("[DEBUG]", l.prefix, " ", msg, format(kvs))
	}
}

func (l *stdLogger) Info(msg string, kvs ...any) {
	l.logger.Print("[INFO]", l.prefix, " ", msg, format(kvs))
}

func (l *stdLogger) Error(err error, kvs ...any) {
	l.logger.Print("[ERROR]", l.prefix, " ", err, format(kvs))
}

func format(kvs []any) string {
	var text []byte
	for key, value := range fields(kvs) {
		text = fmt.Appendf(text, " %s=%v", key, value)
	}
	return string(text)
}

// Match Clue's handling of an unmatched key so a malformed log call cannot
// abort the operation it is reporting.
func fields(kvs []any) iter.Seq2[string, any] {
	return func(yield func(string, any) bool) {
		for i := 0; i < len(kvs); i += 2 {
			var value any = "<no-value>"
			if i+1 < len(kvs) {
				value = kvs[i+1]
			}
			if !yield(fmt.Sprint(kvs[i]), value) {
				return
			}
		}
	}
}

func (l *clueLogger) EnableDebug() {
	l.logContext = cluelog.Context(l.logContext, cluelog.WithDebug())
}

func (l *clueLogger) WithPrefix(kvs ...any) Logger {
	return &clueLogger{
		logContext: cluelog.With(l.logContext, toFields(kvs...)...),
	}
}

func (l *clueLogger) Debug(msg string, kvs ...any) {
	kvs = append([]any{"msg", msg}, kvs...)
	cluelog.Debug(l.logContext, toFields(kvs...)...)
}

func (l *clueLogger) Info(msg string, kvs ...any) {
	kvs = append([]any{"msg", msg}, kvs...)
	cluelog.Info(l.logContext, toFields(kvs...)...)
}

func (l *clueLogger) Error(err error, kvs ...any) {
	cluelog.Error(l.logContext, err, toFields(kvs...)...)
}

func toFields(kvs ...any) []cluelog.Fielder {
	out := make([]cluelog.Fielder, 0, (len(kvs)+1)/2)
	for key, value := range fields(kvs) {
		out = append(out, cluelog.KV{K: key, V: value})
	}
	return out
}
