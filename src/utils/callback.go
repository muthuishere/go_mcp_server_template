package utils

import "log/slog"

// DefaultProgressCallback is used when no callback is provided
func DefaultProgressCallback(message string) {
	slog.Info(message)
}

// ProgressCallback is a function type for reporting progress
type ProgressCallback func(message string)

// ResultCallback is a function type for reporting final result
type ResultCallback func(result interface{})

// ErrorCallback is a function type for reporting errors
type ErrorCallback func(err error)
