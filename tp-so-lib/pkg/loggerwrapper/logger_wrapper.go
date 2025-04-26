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

func LoggerWrapperByFileFactory(fileName string, logLevel string) *LoggerWrapper {
	file, _ := os.OpenFile(baseLogFilePath+fileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)

	handler := slog.NewTextHandler(file, &slog.HandlerOptions{Level: logLevelFromString(logLevel)})
	return newLoggerWrapper(
		slog.New(handler),
		file,
	)
}

func logLevelFromString(logLevel string) slog.Level {
	switch logLevel {
	case "TRACE":
		return slog.LevelDebug
	case "DEBUG":
		return slog.LevelDebug
	case "INFO":
		return slog.LevelInfo
	case "WARNING":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return -1
	}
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
