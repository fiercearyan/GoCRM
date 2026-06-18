// Package logger provides structured JSON logging built on log/slog.
// Every log record is automatically enriched with the request-scoped fields
// mandated by the Constitution (trace_id, request_id, service, user_id) when
// they are present on the context.
package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/gocrm/pkg/ctxkeys"
)

// Logger wraps slog.Logger with context-aware helpers.
type Logger struct {
	*slog.Logger
}

// New builds a JSON logger bound to a service name at the given level.
func New(service, level string) *Logger {
	return NewWithWriter(os.Stdout, service, level)
}

// NewWithWriter is like New but writes to w (useful in tests).
func NewWithWriter(w io.Writer, service, level string) *Logger {
	base := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: parseLevel(level)})
	h := &contextHandler{Handler: base}
	l := slog.New(h).With(slog.String("service", service))
	return &Logger{Logger: l}
}

// Ctx returns a logger that, for this single call chain, includes the
// request-scoped fields found on ctx.
func (l *Logger) Ctx(ctx context.Context) *slog.Logger {
	return l.Logger.With(contextAttrs(ctx)...)
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(level) {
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

// contextHandler injects request-scoped attributes on every record so callers
// that pass a context (e.g. slog's *Context methods) get correlation fields
// without restating them.
type contextHandler struct {
	slog.Handler
}

func (h *contextHandler) Handle(ctx context.Context, r slog.Record) error {
	r.AddAttrs(asAttrs(contextAttrs(ctx))...)
	return h.Handler.Handle(ctx, r)
}

func (h *contextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &contextHandler{Handler: h.Handler.WithAttrs(attrs)}
}

func (h *contextHandler) WithGroup(name string) slog.Handler {
	return &contextHandler{Handler: h.Handler.WithGroup(name)}
}

func contextAttrs(ctx context.Context) []any {
	if ctx == nil {
		return nil
	}
	var attrs []any
	if v := ctxkeys.TraceID(ctx); v != "" {
		attrs = append(attrs, slog.String("trace_id", v))
	}
	if v := ctxkeys.RequestID(ctx); v != "" {
		attrs = append(attrs, slog.String("request_id", v))
	}
	if v := ctxkeys.UserID(ctx); v != "" {
		attrs = append(attrs, slog.String("user_id", v))
	}
	return attrs
}

func asAttrs(kv []any) []slog.Attr {
	out := make([]slog.Attr, 0, len(kv))
	for _, v := range kv {
		if a, ok := v.(slog.Attr); ok {
			out = append(out, a)
		}
	}
	return out
}
