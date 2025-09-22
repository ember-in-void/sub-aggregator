package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"runtime"
	"sync"
)

type CustomLogger struct {
	infoLogger *log.Logger
	warnLogger *log.Logger
	errLogger  *log.Logger
	mu         sync.RWMutex
}

func NewCustomLogger() (*CustomLogger, error) {
	flags := log.Ldate | log.Ltime

	err := os.MkdirAll("logs", 0o755)
	if err != nil {
		return nil, fmt.Errorf("failed to create logs directory: %w", err)
	}

	fileInfo, err := os.OpenFile("logs/info.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o666)
	if err != nil {
		return nil, fmt.Errorf("failed to open info log file: %w", err)
	}
	fileWarn, err := os.OpenFile("logs/warning.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o666)
	if err != nil {
		return nil, fmt.Errorf("failed to open warning log file: %w", err)
	}
	fileErr, err := os.OpenFile("logs/error.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o666)
	if err != nil {
		return nil, fmt.Errorf("failed to open error log file: %w", err)
	}

	infoWriter := io.MultiWriter(os.Stdout, fileInfo)
	warnWriter := io.MultiWriter(os.Stdout, fileWarn)
	errWriter := io.MultiWriter(os.Stderr, fileErr)

	logger := &CustomLogger{
		infoLogger: log.New(infoWriter, "INFO: ", flags),
		warnLogger: log.New(warnWriter, "WARN: ", flags),
		errLogger:  log.New(errWriter, "ERROR: ", flags),
	}

	return logger, nil
}

func (l *CustomLogger) Info(msg ...any) {
	l.logWithCaller(l.infoLogger, msg...)
}

func (l *CustomLogger) Warn(msg ...any) {
	l.logWithCaller(l.warnLogger, msg...)
}

func (l *CustomLogger) Error(msg ...any) {
	l.logWithCaller(l.errLogger, msg...)
}

func (l *CustomLogger) logWithCaller(logger *log.Logger, msg ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()

	_, file, line, ok := runtime.Caller(2)
	if !ok {
		file = "???"
		line = 0
	}

	prefix := fmt.Sprintf("[%s:%d]", file, line)
	logger.Println(append([]any{prefix}, msg...)...)
}
