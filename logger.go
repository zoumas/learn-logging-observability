package main

import (
	"bufio"
	"errors"
	"fmt"
	"log/slog"
	"os"

	pkgerr "github.com/pkg/errors"
)

type closeFunc func() error

func initializeLogger(filename string) (*slog.Logger, closeFunc, error) {
	debugHandler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level:       slog.LevelDebug,
		ReplaceAttr: replaceAttr,
	})

	if filename == "" {
		return slog.New(debugHandler), func() error { return nil }, nil
	}

	file, err := os.OpenFile(filename, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, func() error { return nil }, fmt.Errorf("creating log file: %w", err)
	}

	bufferedFile := bufio.NewWriterSize(file, 8192)

	infoHandler := slog.NewJSONHandler(bufferedFile, &slog.HandlerOptions{
		Level:       slog.LevelInfo,
		ReplaceAttr: replaceAttr,
	})

	multiHandler := slog.NewMultiHandler(debugHandler, infoHandler)

	logger := slog.New(multiHandler)
	return logger, func() error {
		return errors.Join(bufferedFile.Flush(), file.Close())
	}, nil
}

type stackTracer interface {
	error
	StackTrace() pkgerr.StackTrace
}

func replaceAttr(groups []string, a slog.Attr) slog.Attr {
	if a.Key == "error" {
		err, ok := a.Value.Any().(error)
		if !ok {
			return a
		}

		stackErr, ok := errors.AsType[stackTracer](err)
		if !ok {
			return a
		}

		return slog.GroupAttrs("error", slog.Attr{
			Key:   "message",
			Value: slog.StringValue(stackErr.Error()),
		},
			slog.Attr{
				Key:   "stack_trace",
				Value: slog.StringValue(fmt.Sprintf("%+v", stackErr.StackTrace())),
			})
	}

	return a
}
