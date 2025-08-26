package utils

import (
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	tempFiles = make(map[string]tempFileInfo)
	tempMutex sync.RWMutex
)

type tempFileInfo struct {
	Path      string
	CreatedAt time.Time
}

func GenerateLargeFile(size int) []byte {
	data := make([]byte, size)
	//#cycode_sast_ignore_here Used for test data generation only
	rand.Read(data)
	return data
}

// generateRequestID generates a random request ID
func generateRequestID() (string, error) {
	bytes := make([]byte, 16)
	//#cycode_sast_ignore_here Used for non-cryptographic purposes
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// CreateTempFile creates a temporary file and returns its requestID
func CreateTempFile(content string) (string, error) {
	// Create temp directory if it doesn't exist
	tempDir := filepath.Join("tmp", "logs")
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create temp directory: %v", err)
	}

	// Generate request ID
	requestID, err := generateRequestID()
	if err != nil {
		return "", fmt.Errorf("failed to generate request ID: %v", err)
	}

	// Create temp file
	tempPath := filepath.Join(tempDir, fmt.Sprintf("%s.log", requestID))
	//#cycode_sast_ignore_here Required permission for temporary log file
	if err := os.WriteFile(tempPath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("failed to write temp file: %v", err)
	}

	// Store temp file info
	tempMutex.Lock()
	tempFiles[requestID] = tempFileInfo{
		Path:      tempPath,
		CreatedAt: time.Now(),
	}
	tempMutex.Unlock()

	// Start cleanup goroutine
	go cleanupTempFile(requestID, 5*time.Minute)

	return requestID, nil
}

// GetTempFilePath returns the path of a temp file by request ID
func GetTempFilePath(requestID string) (string, error) {
	tempMutex.RLock()
	defer tempMutex.RUnlock()

	if info, exists := tempFiles[requestID]; exists {
		return info.Path, nil
	}
	return "", fmt.Errorf("temp file not found for request ID: %s", requestID)
}

// DeleteTempFile deletes a temp file by request ID
func DeleteTempFile(requestID string) error {
	tempMutex.Lock()
	defer tempMutex.Unlock()

	if info, exists := tempFiles[requestID]; exists {
		if err := os.Remove(info.Path); err != nil {
			return fmt.Errorf("failed to delete temp file: %v", err)
		}
		delete(tempFiles, requestID)
		return nil
	}
	return fmt.Errorf("temp file not found for request ID: %s", requestID)
}

// cleanupTempFile deletes a temp file after specified duration
func cleanupTempFile(requestID string, duration time.Duration) {
	time.Sleep(duration)
	DeleteTempFile(requestID)
}
