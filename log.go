package xlog

import (
	"fmt"
	"os"

	"xswitch.cn/core/xlog/formatter"

	"github.com/sirupsen/logrus"
)

var (
	// the local logger
	logger *logrus.Logger = logrus.New()

	// default log level is info
	level = logrus.TraceLevel

	// prefix for all messages
	prefix string
)

const (
	// PanicLevel level, highest level of severity. Logs and then calls panic with the
	// message passed to Debug, Info, ...
	PanicLevel logrus.Level = iota
	// FatalLevel level. Logs and then calls `logger.Exit(1)`. It will exit even if the
	// logging level is set to Panic.
	FatalLevel
	// ErrorLevel level. Logs. Used for errors that should definitely be noted.
	// Commonly used for hooks to send errors to an error tracking service.
	ErrorLevel
	// WarnLevel level. Non-critical entries that deserve eyes.
	WarnLevel
	// InfoLevel level. General operational entries about what's going on inside the
	// application.
	InfoLevel
	// DebugLevel level. Usually only enabled when debugging. Very verbose logging.
	DebugLevel
	// TraceLevel level. Designates finer-grained informational events than the Debug.
	TraceLevel
)

func init() {
	switch os.Getenv("MICRO_LOG_LEVEL") {
	case "trace":
		level = logrus.TraceLevel
	case "debug":
		level = logrus.DebugLevel
	case "warn":
		level = logrus.WarnLevel
	case "info":
		level = logrus.InfoLevel
	case "error":
		level = logrus.ErrorLevel
	case "fatal":
		level = logrus.FatalLevel
	}

	logger.SetLevel(level)
	logger.SetReportCaller(true)
	logger.SetFormatter(&formatter.Formatter{
		HideKeys:        false,
		TimestampFormat: "2006-01-02 15:04:05.000",
	})
}

// SetCaller 是否显示调用位置
func SetCaller(isReport bool) {
	logger.SetReportCaller(isReport)
}

// Log makes use of github.com/go-log/log.Log
func Log(v ...interface{}) {
	if len(prefix) > 0 {
		logger.Log(logrus.InfoLevel, append([]interface{}{prefix, " "}, v...)...)
		return
	}
	logger.Log(logrus.InfoLevel, v...)
}

// Logf makes use of github.com/go-log/log.Logf
func Logf(format string, v ...interface{}) {
	if len(prefix) > 0 {
		format = prefix + " " + format
	}
	logger.Logf(logrus.InfoLevel, format, v...)
}

// WithLevel logs with the level specified
func WithLevel(l logrus.Level, v ...interface{}) {
	if l > level {
		return
	}
	logger.Log(l, v...)
}

// WithLevelf logs with the level specified
func WithLevelf(l logrus.Level, format string, v ...interface{}) {
	if l > level {
		return
	}
	logger.Logf(l, format, v...)
}

// Trace provides trace level logging
func Trace(v ...interface{}) {
	WithLevel(logrus.TraceLevel, v...)
}

// Tracef provides trace level logging
func Tracef(format string, v ...interface{}) {
	WithLevelf(logrus.TraceLevel, format, v...)
}

// Debug provides debug level logging
func Debug(v ...interface{}) {
	WithLevel(logrus.DebugLevel, v...)
}

// Debugf provides debug level logging
func Debugf(format string, v ...interface{}) {
	WithLevelf(logrus.DebugLevel, format, v...)
}

// Warn provides warn level logging
func Warn(v ...interface{}) {
	WithLevel(logrus.WarnLevel, v...)
}

// Warnf provides warn level logging
func Warnf(format string, v ...interface{}) {
	WithLevelf(logrus.WarnLevel, format, v...)
}

// Info provides info level logging
func Info(v ...interface{}) {
	WithLevel(logrus.InfoLevel, v...)
}

// Infof provides info level logging
func Infof(format string, v ...interface{}) {
	WithLevelf(logrus.InfoLevel, format, v...)
}

// Error provides warn level logging
func Error(v ...interface{}) {
	WithLevel(logrus.ErrorLevel, v...)
}

// Errorf provides warn level logging
func Errorf(format string, v ...interface{}) {
	WithLevelf(logrus.ErrorLevel, format, v...)
}

// Fatal logs with Log and then exits with os.Exit(1)
func Fatal(v ...interface{}) {
	WithLevel(logrus.FatalLevel, v...)
	os.Exit(1)
}

// Fatalf logs with Logf and then exits with os.Exit(1)
func Fatalf(format string, v ...interface{}) {
	WithLevelf(logrus.FatalLevel, format, v...)
	os.Exit(1)
}

// GetLogger returns the local logger
func GetLogger() *logrus.Logger {
	return logger
}

// SetLevel sets the log level
func SetLevel(l logrus.Level) {
	level = l
}

// GetLevel returns the current level
func GetLevel() logrus.Level {
	return level
}

// SetPrefix Set a prefix for the logger
func SetPrefix(p string) {
	prefix = p
}

// Name Set service name
func Name(name string) {
	prefix = fmt.Sprintf("[%s]", name)
}
