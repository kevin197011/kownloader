// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package logger

import (
	"log"
	"os"
)

var (
	debugEnabled = false
	logger       = log.New(os.Stderr, "", log.LstdFlags)
)

// SetDebug enables or disables debug logging
func SetDebug(enabled bool) {
	debugEnabled = enabled
}

// IsDebugEnabled returns whether debug logging is enabled
func IsDebugEnabled() bool {
	return debugEnabled
}

// Debug logs a debug message (only if debug is enabled)
func Debug(format string, v ...interface{}) {
	if debugEnabled {
		logger.Printf("[DEBUG] "+format, v...)
	}
}

// Info logs an info message
func Info(format string, v ...interface{}) {
	logger.Printf("[INFO] "+format, v...)
}

// Warn logs a warning message
func Warn(format string, v ...interface{}) {
	logger.Printf("[WARN] "+format, v...)
}

// Error logs an error message
func Error(format string, v ...interface{}) {
	logger.Printf("[ERROR] "+format, v...)
}

// Fatal logs a fatal error and exits
func Fatal(format string, v ...interface{}) {
	logger.Fatalf("[FATAL] "+format, v...)
}

// Debugf is an alias for Debug (for consistency)
func Debugf(format string, v ...interface{}) {
	Debug(format, v...)
}

// Infof is an alias for Info (for consistency)
func Infof(format string, v ...interface{}) {
	Info(format, v...)
}

// Warnf is an alias for Warn (for consistency)
func Warnf(format string, v ...interface{}) {
	Warn(format, v...)
}

// Errorf is an alias for Error (for consistency)
func Errorf(format string, v ...interface{}) {
	Error(format, v...)
}

// Fatalf is an alias for Fatal (for consistency)
func Fatalf(format string, v ...interface{}) {
	Fatal(format, v...)
}

// SetOutput sets the output destination for the logger
func SetOutput(w *os.File) {
	logger.SetOutput(w)
}

// Printf logs a message without prefix (for compatibility)
func Printf(format string, v ...interface{}) {
	logger.Printf(format, v...)
}

// Print logs a message without prefix (for compatibility)
func Print(v ...interface{}) {
	logger.Print(v...)
}

// Println logs a message with newline without prefix (for compatibility)
func Println(v ...interface{}) {
	logger.Println(v...)
}

// DebugJSON logs a debug message with JSON-like formatting
func DebugJSON(label string, data interface{}) {
	if debugEnabled {
		Debug("%s: %+v", label, data)
	}
}

// DebugString logs a debug message with string content (truncated if too long)
func DebugString(label string, content string, maxLen int) {
	if debugEnabled {
		if maxLen > 0 && len(content) > maxLen {
			Debug("%s (truncated, length: %d):\n%s...", label, len(content), content[:maxLen])
		} else {
			Debug("%s (length: %d):\n%s", label, len(content), content)
		}
	}
}

