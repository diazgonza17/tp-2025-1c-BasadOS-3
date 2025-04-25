package loggerwrapper

import (
	"fmt"
	"log/slog"
	"os"
	"sync"
)

type LoggerWrapper struct {
	logger *slog.Logger
	file   *os.File
	mu     sync.Mutex
}

func LoggerWrapperByFileFactory(fileName string) *LoggerWrapper {
	file, _ := os.OpenFile(baseLogFilePath+fileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)

	handler := slog.NewTextHandler(file, nil)
	return newLoggerWrapper(
		slog.New(handler),
		file,
	)
}

func newLoggerWrapper(logger *slog.Logger, file *os.File) *LoggerWrapper {
	return &LoggerWrapper{
		logger: logger,
		file:   file,
	}
}

func (lw *LoggerWrapper) Info(args ...any) {
	lw.mu.Lock()
	defer lw.mu.Unlock()
	lw.logger.Info(fmt.Sprint(args...))
}

func (lw *LoggerWrapper) CloseFile() error {
	lw.mu.Lock()
	defer lw.mu.Unlock()
	return lw.file.Close()
}
