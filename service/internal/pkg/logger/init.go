package logger

import (
	"log/slog"
	"os"
)

type Logger struct {
	logger *slog.Logger
}

func New() *Logger {
	options := slog.HandlerOptions{Level: slog.LevelInfo}

	h := slog.NewJSONHandler(os.Stdout, &options)

	logger := slog.New(h)

	return &Logger{logger: logger}
}

func (l *Logger) WriteInfo(msg, source string) {
	l.logger.Info(msg, "source", source)
}

func (l *Logger) WriteError(msg, source string) {
	l.logger.Error(msg, "source", source)
}

func (l *Logger) WriteWarn(msg, source string) {
	l.logger.Warn(msg, "source", source)
}

func (l *Logger) WriteFatal(msg, source string) {
	l.logger.Error(msg, "source", source)

	os.Exit(1)
}

func (l *Logger) WriteDebug(msg, source string) {
	l.logger.Debug(msg, "source", source)
}

func (l *Logger) GetSlog() *slog.Logger {
	return l.logger
}
