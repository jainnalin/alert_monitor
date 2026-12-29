// Package console wires up process logging and installs the default slog
// logger with the project's output format.
package console

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime"
	"strings"
)

// Setup installs the default logger. Verbose mode renders level, timestamp,
// project name and caller location; otherwise only the message is printed.
func Setup(verbose bool, appName string) {
	slog.SetDefault(slog.New(NewHandler(os.Stderr, appName, verbose)))
}

// Handler is a slog.Handler producing the compact line format used by this
// tool: "[LEVEL] 15:04:05 - app - file:line - msg" when verbose, else "msg".
type Handler struct {
	w        io.Writer
	appName  string
	verbose  bool
	minLevel slog.Level
}

func NewHandler(w io.Writer, appName string, verbose bool) *Handler {
	level := slog.LevelInfo
	if verbose {
		level = slog.LevelDebug
	}
	return &Handler{w: w, appName: appName, verbose: verbose, minLevel: level}
}

func (h *Handler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.minLevel
}

func (h *Handler) Handle(_ context.Context, r slog.Record) error {
	var b strings.Builder
	if h.verbose {
		fmt.Fprintf(&b, "[%s] %s - %s", strings.ToUpper(r.Level.String()), r.Time.Format("15:04:05"), h.appName)
		if r.PC != 0 {
			frame, _ := runtime.CallersFrames([]uintptr{r.PC}).Next()
			file := frame.File
			if h.appName != "" {
				if idx := strings.Index(file, h.appName); idx >= 0 {
					file = file[idx+len(h.appName):]
				}
			}
			fmt.Fprintf(&b, " - %s:%d", file, frame.Line)
		}
		fmt.Fprintf(&b, " - %s", r.Message)
	} else {
		b.WriteString(r.Message)
	}
	r.Attrs(func(a slog.Attr) bool {
		fmt.Fprintf(&b, " %s=%s", a.Key, a.Value)
		return true
	})
	b.WriteByte('\n')
	_, err := io.WriteString(h.w, b.String())
	return err
}

func (h *Handler) WithAttrs([]slog.Attr) slog.Handler { return h }

func (h *Handler) WithGroup(string) slog.Handler { return h }
