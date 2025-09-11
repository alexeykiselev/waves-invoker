package internal

import (
	"io"
	"log/slog"
	"os"

	"github.com/lmittmann/tint"
	"github.com/mattn/go-isatty"
)

// NewPrettyHandler creates a new slog handler based on the specified logger type and level.
func NewPrettyHandler(verbose bool) slog.Handler {
	level := slog.LevelInfo
	if verbose {
		level = slog.LevelDebug
	}
	return newPrettyHandler(level, os.Stdout)
}

func newPrettyHandler(level slog.Level, w io.Writer) slog.Handler {
	type fd interface{ Fd() uintptr }
	colorize := false
	if f, ok := w.(fd); ok {
		colorize = isatty.IsTerminal(f.Fd())
	}
	handler := tint.NewHandler(w, &tint.Options{
		Level:      level,
		TimeFormat: "2006-01-02T15:04:05.000Z07:00",
		NoColor:    !colorize,
	})
	return handler
}
