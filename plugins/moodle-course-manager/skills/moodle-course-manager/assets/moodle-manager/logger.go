package main

import (
    "io"
    "log"
    "os"
    "strings"
)

// LogLevel controls log verbosity
type LogLevel int

const (
    DebugLevel LogLevel = iota
    InfoLevel
    WarnLevel
    ErrorLevel
)

// Logger is a minimal logging interface with level-filtered output
type Logger interface {
    Debugf(format string, args ...interface{})
    Infof(format string, args ...interface{})
    Warnf(format string, args ...interface{})
    Errorf(format string, args ...interface{})
}

// StdLogger is a concrete logger that writes to an io.Writer with level control
type StdLogger struct {
    level  LogLevel
    logger *log.Logger
}

func NewStdLogger(out io.Writer, level LogLevel) *StdLogger {
    return &StdLogger{level: level, logger: log.New(out, "", log.LstdFlags)}
}

func (l *StdLogger) logIf(level LogLevel, prefix string, format string, args ...interface{}) {
    if level < l.level {
        return
    }
    l.logger.Printf(prefix+format, args...)
}

func (l *StdLogger) Debugf(format string, args ...interface{}) {
    l.logIf(DebugLevel, "[DEBUG] ", format, args...)
}
func (l *StdLogger) Infof(format string, args ...interface{}) {
    l.logIf(InfoLevel, "[INFO] ", format, args...)
}
func (l *StdLogger) Warnf(format string, args ...interface{}) {
    l.logIf(WarnLevel, "[WARN] ", format, args...)
}
func (l *StdLogger) Errorf(format string, args ...interface{}) {
    l.logIf(ErrorLevel, "[ERROR] ", format, args...)
}

// noOpLogger implements Logger but discards all logs
type noOpLogger struct{}

func (n *noOpLogger) Debugf(string, ...interface{}) {}
func (n *noOpLogger) Infof(string, ...interface{})  {}
func (n *noOpLogger) Warnf(string, ...interface{})  {}
func (n *noOpLogger) Errorf(string, ...interface{}) {}

// NewLoggerFromEnv configures a logger based on environment variables
func NewLoggerFromEnv() Logger {
    // Determine level
    level := InfoLevel
    if s := os.Getenv("MOODLE_LOG_LEVEL"); s != "" {
        switch strings.ToLower(s) {
        case "debug":
            level = DebugLevel
        case "info":
            level = InfoLevel
        case "warn", "warning":
            level = WarnLevel
        case "error":
            level = ErrorLevel
        }
    }

    // Determine output
    out := os.Stdout
    if v := os.Getenv("MOODLE_LOG_OUTPUT"); v != "" {
        switch strings.ToLower(v) {
        case "stderr":
            out = os.Stderr
        default:
            if strings.HasPrefix(v, "file:") {
                path := strings.TrimPrefix(v, "file:")
                f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
                if err == nil {
                    out = f
                }
            }
        }
    }

    return NewStdLogger(out, level)
}
