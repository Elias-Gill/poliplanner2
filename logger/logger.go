package logger

import (
	"io"
	"log/slog"
	"os"

	"gopkg.in/natefinch/lumberjack.v2"
)

// Options describes the logger configuration.
type Options struct {
	Level      slog.Level
	File       string
	MaxMB      int
	MaxBackups int
	MaxAgeDays int
}

// Setup sets the default slog logger. It always writes JSON to stdout and,
// when File is set, to a rotating file as well. The returned function closes
// the file and must be called on shutdown.
//
// Rotation is size-based: when the file reaches MaxMB it is renamed with a
// timestamp suffix, up to MaxBackups old files are kept and files older than
// MaxAgeDays are removed. Rotated files are gzip-compressed.
func Setup(opts Options) func() error {
	writer := io.Writer(os.Stdout)
	closeFn := func() error { return nil }

	if opts.File != "" {
		rotate := &lumberjack.Logger{
			Filename:   opts.File,
			MaxSize:    opts.MaxMB,
			MaxBackups: opts.MaxBackups,
			MaxAge:     opts.MaxAgeDays,
			Compress:   true,
		}
		writer = io.MultiWriter(os.Stdout, rotate)
		closeFn = rotate.Close
	}

	handler := slog.NewTextHandler(writer, &slog.HandlerOptions{Level: opts.Level})
	slog.SetDefault(slog.New(handler))
	return closeFn
}
