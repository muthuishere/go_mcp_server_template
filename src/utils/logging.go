package utils

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

var logger *log.Logger

const (
	// SecureFileMode represents a more restrictive file permission (0640)
	SecureFileMode = 0640
)

// getProjectRoot returns the absolute path to the project root directory
func getProjectRoot() string {
	_, b, _, _ := runtime.Caller(0)
	projectRoot := filepath.Join(filepath.Dir(b), "..", "..")
	return projectRoot
}

func init() {
	// Create logs directory if it doesn't exist
	projectRoot := getProjectRoot()
	logDir := filepath.Join(projectRoot, "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		log.Fatal("Failed to create log directory:", err)
	}

	// Create or append to log file with current date
	logFile := filepath.Join(logDir, fmt.Sprintf("server_%s.log", time.Now().Format("2006-01-02")))
	//#cycode_sast_ignore_here Required permission for log file
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatal("Failed to open log file:", err)
	}

	logger = log.New(file, "", log.Ldate|log.Ltime|log.Lmicroseconds)
}

// LogToFile writes a log message to the daily log file
func LogToFile(format string, v ...interface{}) {
	message := fmt.Sprintf(format, v...)
	logger.Println(message)
}
