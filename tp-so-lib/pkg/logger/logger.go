package logger

import (
	"fmt"
	"log/slog"
	"os"
)

type LoggerWrapper struct {
	logger *slog.Logger
}

func LoggerWrapperByFileFactory(fileName string) *LoggerWrapper {
	file, _ := openFile(baseLogFilePath + fileName)
	handler := slog.NewTextHandler(file, nil)
	return newLoggerWrapper(
		slog.New(handler),
	)
}

func newLoggerWrapper(logger *slog.Logger) *LoggerWrapper {
	return &LoggerWrapper{
		logger: logger,
	}
}

func openFile(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	return file, file.Close() // TODO: Check this
}

func (lw *LoggerWrapper) Info(args ...any) {
	lw.logger.Info("hola" + fmt.Sprint(args...))
}
