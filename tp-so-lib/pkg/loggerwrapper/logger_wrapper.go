package loggerwrapper

import (
	"fmt"
	"log/slog"
	"os"
	"sync"
)

type LoggerWrapper struct {
	screenLogger *slog.Logger
	fileLogger   *slog.Logger
	mu           sync.Mutex
	logFile      *os.File
}

func LoggerWrapperByFileFactory(filePath string, logLevel string) *LoggerWrapper {
	file, _ := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	fileHandler := slog.NewTextHandler(file, &slog.HandlerOptions{Level: logLevelFromString(logLevel)})
	screenHandler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: logLevelFromString(logLevel)})

	fileLogger := slog.New(fileHandler)
	screenLogger := slog.New(screenHandler)
	return newLoggerWrapper(fileLogger, screenLogger)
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

func newLoggerWrapper(logger *slog.Logger, screenLogger *slog.Logger) *LoggerWrapper {
	return &LoggerWrapper{
		screenLogger: screenLogger,
		fileLogger:   logger,
	}
}

func (lw *LoggerWrapper) CloseFile() {
	_ = lw.logFile.Close()
}

func (lw *LoggerWrapper) Info(msg string, args ...any) {
	lw.mu.Lock()
	defer lw.mu.Unlock()

	lw.fileLogger.Info(msg, "args", fmt.Sprint(args))
}

func (lw *LoggerWrapper) Warn(msg string, args ...any) {
	lw.mu.Lock()
	defer lw.mu.Unlock()

	lw.fileLogger.Warn(msg, "args", fmt.Sprint(args))
}

func (lw *LoggerWrapper) Error(msg string, args ...any) {
	lw.mu.Lock()
	defer lw.mu.Unlock()

	lw.fileLogger.Error(msg, "args", fmt.Sprint(args))
}

func (lw *LoggerWrapper) Debug(msg string, args ...any) {
	lw.mu.Lock()
	defer lw.mu.Unlock()

	lw.fileLogger.Debug(msg, "args", fmt.Sprint(args))
}

func (lw *LoggerWrapper) ScreenLogger() *slog.Logger {
	return lw.screenLogger
}
