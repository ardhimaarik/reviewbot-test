package logger

import (
	"fmt"
	"time"
)

type Level string

const (
	INFO  Level = "INFO"
	ERROR Level = "ERROR"
	DEBUG Level = "DEBUG"
)

type Logger struct {
	prefix string
}

func New(prefix string) *Logger {
	return &Logger{prefix: prefix}
}

func (l *Logger) Log(level Level, msg string) {
	fmt.Printf("[%s] %s %s: %s\n", time.Now().Format(time.RFC3339), l.prefix, level, msg)
}

func (l *Logger) Info(msg string) {
	l.Log(INFO, msg)
}

func (l *Logger) Error(msg string) {
	l.Log(ERROR, msg)
}
