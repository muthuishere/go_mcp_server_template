package utils

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// StreamHandlerFunc defines the function signature for stream handler functions
type StreamHandlerFunc func(c *gin.Context, progressCb ProgressCallback, resultCb ResultCallback, errorCb ErrorCallback)

// WithStreamHandler wraps a StreamHandlerFunc to create a gin.HandlerFunc
func WithStreamHandler(handlerFunc StreamHandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Set appropriate headers
		c.Header("Content-Type", "application/x-ndjson")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Cache-Control", "no-cache")

		flusher, ok := c.Writer.(http.Flusher)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Streaming unsupported!"})
			return
		}

		// Create channels for coordination
		progressChan := make(chan string)
		resultChan := make(chan interface{})
		errorChan := make(chan error)
		doneChan := make(chan struct{})

		// Define callbacks
		progressCb := func(message string) {
			progressChan <- message
		}

		resultCb := func(result interface{}) {
			slog.Info(fmt.Sprintf("resultCb received: %v", result))
			resultChan <- result
		}

		errCb := func(err error) {
			errorChan <- err
		}

		// Start processing in a goroutine
		go func() {
			defer close(doneChan)
			defer close(progressChan)
			defer close(resultChan)
			defer close(errorChan)

			// Execute the handler function with callbacks
			handlerFunc(c, progressCb, resultCb, errCb)
		}()

		// Handle streaming responses
		for {
			select {
			case progress, ok := <-progressChan:
				if !ok {
					return
				}
				logData := gin.H{"log": progress}
				logBytes, err := json.Marshal(logData)
				if err != nil {
					slog.Error("Failed to marshal progress data", "error", err)
					continue
				}
				if _, err := c.Writer.Write(append(logBytes, '\n')); err != nil {
					slog.Error("Failed to write progress data", "error", err)
					return
				}
				flusher.Flush()

			case result, ok := <-resultChan:
				if !ok {
					slog.Info("result channel closed")
					return
				}
				resultData := gin.H{"status": "success", "data": result}
				resultBytes, err := json.Marshal(resultData)
				if err != nil {
					slog.Error("Failed to marshal result data", "error", err)
					return
				}
				slog.Info("sending result back")
				if _, err := c.Writer.Write(append(resultBytes, '\n')); err != nil {
					slog.Error("Failed to write result data", "error", err)
					return
				}
				flusher.Flush()
				return

			case err, ok := <-errorChan:
				if !ok {
					return
				}
				slog.Error("Handler error received", "error", err)
				errorData := gin.H{"status": "failure", "error": err.Error()}
				errorBytes, marshalErr := json.Marshal(errorData)
				if marshalErr != nil {
					slog.Error("Failed to marshal error data", "error", marshalErr)
					return
				}
				if _, writeErr := c.Writer.Write(append(errorBytes, '\n')); writeErr != nil {
					slog.Error("Failed to write error data", "error", writeErr)
					return
				}
				flusher.Flush()
				return

			case <-doneChan:
				slog.Info("Handler completed")
				return

			case <-c.Request.Context().Done():
				slog.Info("request context done, client closed connection")
				return
			}
		}
	}
}
