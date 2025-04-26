package loggerwrapper

import (
	"fmt"
	"log/slog"
	"os"
	"sync"
)

type LoggerWrapper struct {
	logger  *slog.Logger
	mu      sync.Mutex
	logFile *os.File
}

func LoggerWrapperByFileFactory(filePath string, logLevel string) *LoggerWrapper {
	file, _ := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	handler := slog.NewTextHandler(file, &slog.HandlerOptions{Level: logLevelFromString(logLevel)})

	return newLoggerWrapper(slog.New(handler))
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

func newLoggerWrapper(logger *slog.Logger) *LoggerWrapper {
	return &LoggerWrapper{
		logger: logger,
	}
}

func (lw *LoggerWrapper) CloseFile() {
	_ = lw.logFile.Close()
}

func (lw *LoggerWrapper) Info(msg string, args ...any) {
	lw.mu.Lock()
	defer lw.mu.Unlock()

	lw.logger.Info(msg, "args", fmt.Sprint(args))
}

func (lw *LoggerWrapper) Warn(msg string, args ...any) {
	lw.mu.Lock()
	defer lw.mu.Unlock()

	lw.logger.Warn(msg, "args", fmt.Sprint(args))
}

func (lw *LoggerWrapper) Error(msg string, args ...any) {
	lw.mu.Lock()
	defer lw.mu.Unlock()

	lw.logger.Error(msg, "args", fmt.Sprint(args))
}

func (lw *LoggerWrapper) Debug(msg string, args ...any) {
	lw.mu.Lock()
	defer lw.mu.Unlock()

	lw.logger.Debug(msg, "args", fmt.Sprint(args))
}
