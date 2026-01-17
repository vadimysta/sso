package sl

import (
	"log/slog"
)

func Env(env string) slog.Attr {
	return slog.String("env", env)
}

func Err(err error) slog.Attr {
	return slog.Attr{
		Key:   "error",
		Value: slog.StringValue(err.Error()),
	}
}