package logger

import (
	"fmt"
	"log"
	"os"
)

type Level string

const (
	DebugLevel Level = "debug"
	InfoLevel  Level = "info"
	WarnLevel  Level = "warn"
	ErrorLevel Level = "error"
)

// Logger is a simple logger wrapper
type Logger struct {
	level Level
}

// New creates a new logger instance
func New(level string) *Logger {
	return &Logger{
		level: Level(level),
	}
}

// Debug logs debug messages
func (l *Logger) Debug(msg string, args ...interface{}) {
	if l.level == DebugLevel {
		log.Printf("[DEBUG] "+msg+"\n", args...)
	}
}

// Info logs informational messages
func (l *Logger) Info(msg string, args ...interface{}) {
	log.Printf("[INFO] "+msg+"\n", args...)
}

// Warn logs warning messages
func (l *Logger) Warn(msg string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "[WARN] "+msg+"\n", args...)
}

// Error logs error messages
func (l *Logger) Error(msg string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "[ERROR] "+msg+"\n", args...)
}

// Fatal logs fatal messages and exits
func (l *Logger) Fatal(msg string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "[FATAL] "+msg+"\n", args...)
	os.Exit(1)
}
