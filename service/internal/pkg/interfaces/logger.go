package interfaces

import "log/slog"

type Logger interface {
	WriteInfo(msg, source string)
	WriteWarn(msg, source string)
	WriteError(msg, source string)
	WriteFatal(msg, source string)
	WriteDebug(msg, source string)
	GetSlog() *slog.Logger
}
