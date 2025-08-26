package utils

import (
	"os"
	"path/filepath"
	"testing"
)

// GetTestDataFile loads a file from the testdata directory at the project root.
// If the file doesn't exist or can't be read, it calls t.Skip to skip the test.
func GetTestDataFile(t *testing.T, filename string) []byte {
	// Start at the src/utils directory
	wd, err := os.Getwd()
	if err != nil {
		t.Skip("Could not get working directory:", err)
	}

	// Navigate up to the project root (from src/utils to root)
	rootDir := filepath.Join(wd, "..", "..")
	if filepath.Base(rootDir) == "src" {
		rootDir = filepath.Join(rootDir, "..")
	}

	// Construct path to test data file
	testFilePath := filepath.Join(rootDir, "testdata", filename)

	// Check if file exists
	if _, err := os.Stat(testFilePath); os.IsNotExist(err) {
		t.Skip("Test data file not found:", testFilePath)
	}

	//#cycode_sast_ignore_here Test file path is validated internally
	data, err := os.ReadFile(testFilePath)
	if err != nil {
		t.Skip("Could not read test data file:", err)
	}

	return data
}
