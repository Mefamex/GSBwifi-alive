package logx

import (
	"context"
	"io"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// consoleHidden lists the attributes that only matter in the log file.
var consoleHidden = map[string]bool{
	"app": true, "version": true, "os": true, "arch": true, "component": true,
	"cycle_id": true, "cycle_seq": true, "running": true,
	"duration_ms": true, "probe_ms": true,
}

// consoleSummaryMessage repeats on the console what the warning before it and
// the progress line after it already say.
const consoleSummaryMessage = "connectivity cycle"

// consoleHandler prints a record as a short header with one value per line.
// The log file keeps the full single-line form.
type consoleHandler struct {
	out   io.Writer
	mu    *sync.Mutex
	level slog.Level
	// all keeps the records and fields that the default console leaves out
	// (-v or debug level).
	all    bool
	muted  []string
	attrs  []slog.Attr
	prefix string
}

func newConsoleHandler(out io.Writer, level slog.Level, all bool, muted []string) consoleHandler {
	return consoleHandler{out: out, mu: &sync.Mutex{}, level: level, all: all, muted: muted}
}

func (h consoleHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level
}

func (h consoleHandler) Handle(_ context.Context, record slog.Record) error {
	if !h.all && record.Level < slog.LevelError &&
		(record.Message == consoleSummaryMessage || slices.Contains(h.muted, record.Message)) {
		return nil
	}
	attrs := append([]slog.Attr(nil), h.attrs...)
	record.Attrs(func(attr slog.Attr) bool {
		attrs = append(attrs, h.qualify(attr))
		return true
	})
	var pairs [][2]string
	width := 0
	for _, attr := range attrs {
		value := attr.Value.Resolve().String()
		if value == "" || (!h.all && (consoleHidden[attr.Key] || (attr.Key == "http_status" && value == "0"))) {
			continue
		}
		pairs = append(pairs, [2]string{attr.Key, printable(value)})
		width = max(width, len(attr.Key))
	}

	var b strings.Builder
	if !record.Time.IsZero() {
		b.WriteString(record.Time.Format("15:04:05") + "  ")
	}
	b.WriteString(levelLabel(record.Level) + "  " + printable(record.Message) + "\n")
	for _, pair := range pairs {
		b.WriteString("    " + pair[0] + strings.Repeat(" ", width-len(pair[0])+2) + pair[1] + "\n")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := io.WriteString(h.out, b.String())
	return err
}

func (h consoleHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	out := h
	out.attrs = append([]slog.Attr(nil), h.attrs...)
	for _, attr := range attrs {
		out.attrs = append(out.attrs, h.qualify(attr))
	}
	return out
}

func (h consoleHandler) WithGroup(name string) slog.Handler {
	if name != "" {
		h.prefix += name + "."
	}
	return h
}

func (h consoleHandler) qualify(attr slog.Attr) slog.Attr {
	attr.Key = h.prefix + attr.Key
	return attr
}

func levelLabel(level slog.Level) string {
	switch {
	case level >= slog.LevelError:
		return "HATA"
	case level >= slog.LevelWarn:
		return "UYARI"
	case level >= slog.LevelInfo:
		return "BİLGİ"
	default:
		return "AYRINTI"
	}
}

// printable quotes a value that could break the line layout or drive the terminal.
func printable(value string) string {
	if !utf8.ValidString(value) {
		return strconv.Quote(value)
	}
	for _, r := range value {
		if !unicode.IsPrint(r) {
			return strconv.Quote(value)
		}
	}
	return value
}
