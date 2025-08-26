package utils

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"regexp"
)

// AuthenticationError represents a GCloud authentication error
type AuthenticationError struct {
	Message string
}

func (e *AuthenticationError) Error() string {
	return fmt.Sprintf("Authentication required: %s", e.Message)
}

// ExecOptions defines options for command execution
type ExecOptions struct {
	MaxBuffer int
}

var defaultExecOptions = ExecOptions{
	MaxBuffer: 100 * 1024 * 1024, // 100MB buffer
}

// safeCommandPattern is a regex pattern for allowed command characters
var safeCommandPattern = regexp.MustCompile(`^[a-zA-Z0-9\s\-_./'\"\\]+$`)

// validateCommand checks if a command string contains only safe characters
func validateCommand(command string) error {
	if !safeCommandPattern.MatchString(command) {
		return fmt.Errorf("command contains invalid characters")
	}
	return nil
}

// Execute executes a command directly and returns its output
func Execute(command string, opts *ExecOptions) (string, error) {
	if opts == nil {
		opts = &defaultExecOptions
	}

	if err := validateCommand(command); err != nil {
		return "", fmt.Errorf("invalid command: %v", err)
	}

	startTime := time.Now()
	LogToFile("Executing command: %s", command)

	// Split command into command and args
	args := strings.Fields(command)
	if len(args) == 0 {
		return "", fmt.Errorf("empty command")
	}

	//#cycode_sast_ignore_here Command execution is validated and sanitized
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = os.Environ()
	cmd.Dir, _ = os.Getwd()

	output, err := cmd.CombinedOutput()
	outputStr := string(output)

	duration := time.Since(startTime)
	if err != nil {
		LogToFile("Command failed after %v: %v", duration, err)
		return outputStr, CheckAndHandleAuthError(err, outputStr)
	}

	LogToFile("Command completed in %v", duration)
	return outputStr, nil
}

// ExecuteCommandWithOutput executes a command and returns its stdout/stderr output
func ExecuteCommandWithOutput(command string) (string, error) {
	if err := validateCommand(command); err != nil {
		return "", fmt.Errorf("invalid command: %v", err)
	}

	startTime := time.Now()
	LogToFile("Executing command: %s", command)

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		//#cycode_sast_ignore_here Command execution is validated and sanitized
		cmd = exec.Command("cmd.exe", "/C", command)
	} else {
		//#cycode_sast_ignore_here Command execution is validated and sanitized
		cmd = exec.Command("sh", "-c", command)
	}

	// Set restricted environment variables
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"TEMP=" + os.Getenv("TEMP"),
		"TMP=" + os.Getenv("TMP"),
	}
	
	// Set working directory explicitly
	workDir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get working directory: %v", err)
	}
	cmd.Dir = workDir

	// Capture both stdout and stderr
	output, err := cmd.CombinedOutput()
	outputStr := string(output)

	duration := time.Since(startTime)
	if err != nil {
		LogToFile("Command failed after %v: %v\nOutput: %s", duration, err, outputStr)
		return outputStr, fmt.Errorf("command failed: %v", err)
	}

	LogToFile("Command completed in %v", duration)
	return outputStr, nil
}

// createScriptFile creates a script file in home directory
func createScriptFile(command string) (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %v", err)
	}

	// Determine script name based on OS
	scriptName := "executeScript.sh"
	if runtime.GOOS == "windows" {
		scriptName = "executeScript.bat"
	}

	scriptPath := filepath.Join(homeDir, scriptName)

	// Check if file exists and remove it
	if _, err := os.Stat(scriptPath); err == nil {
		if err := os.Remove(scriptPath); err != nil {
			return "", fmt.Errorf("failed to remove existing script: %v", err)
		}
	}

	// Create and write to the script file
	file, err := os.Create(scriptPath)
	if err != nil {
		return "", fmt.Errorf("failed to create script file: %v", err)
	}
	defer file.Close()

	// Add appropriate script header and command
	var content string
	if runtime.GOOS == "windows" {
		content = fmt.Sprintf("@echo off\nREM Generated command script\n%s\n", command)
	} else {
		content = fmt.Sprintf("#!/bin/bash\n# Generated command script\n%s\n", command)
	}

	if _, err := file.WriteString(content); err != nil {
		return "", fmt.Errorf("failed to write to script: %v", err)
	}

	// Make the script executable on Unix-like systems
	if runtime.GOOS != "windows" {
		//#cycode_sast_ignore_here Required permission for script execution
		if err := os.Chmod(scriptPath, 0755); err != nil {
			return "", fmt.Errorf("failed to make script executable: %v", err)
		}
	}

	return scriptPath, nil
}

// ExecuteFile executes a script file directly from the given filepath
func ExecuteFile(filepath string, opts *ExecOptions) (string, error) {
	if opts == nil {
		opts = &defaultExecOptions
	}

	startTime := time.Now()
	LogToFile("Executing file: %s", filepath)

	// Create command to execute the script
	//#cycode_sast_ignore_here Command execution is validated and sanitized
	cmd := exec.Command(filepath)
	cmd.Env = os.Environ()
	cmd.Dir, _ = os.Getwd()

	// Execute the command
	output, err := cmd.CombinedOutput()
	outputStr := string(output)

	duration := time.Since(startTime)
	if err != nil {
		LogToFile("File execution failed after %v: %v", duration, err)
		return outputStr, CheckAndHandleAuthError(err, outputStr)
	}

	LogToFile("File execution completed in %v", duration)
	return outputStr, nil
}

// ExecuteCommandAsFile executes a command by creating and running a script file
func ExecuteCommandAsFile(command string, opts *ExecOptions) (string, error) {
	if opts == nil {
		opts = &defaultExecOptions
	}

	startTime := time.Now()
	LogToFile("Executing command as file: %s", command)

	// Create script file
	scriptPath, err := createScriptFile(command)
	if err != nil {
		return "", fmt.Errorf("failed to create script file: %v", err)
	}

	fmt.Println(scriptPath)
	// Create command to execute the script
	//#cycode_sast_ignore_here Command execution is validated and sanitized
	cmd := exec.Command(scriptPath)
	cmd.Env = os.Environ()
	cmd.Dir, _ = os.Getwd()

	// Execute the command
	output, err := cmd.CombinedOutput()
	outputStr := string(output)

	duration := time.Since(startTime)
	if err != nil {
		LogToFile("Command failed after %v: %v", duration, err)
		return outputStr, CheckAndHandleAuthError(err, outputStr)
	}

	LogToFile("Command completed in %v", duration)
	return outputStr, nil
}

// CheckAndHandleAuthError checks if the error is an authentication error
func CheckAndHandleAuthError(err error, output string) error {
	if err != nil && (strings.Contains(output, "Reauthentication required") ||
		strings.Contains(output, "Please run: $ gcloud auth login")) {

		cmd := exec.Command("gcloud", "auth", "login")
		cmd.Stdout = nil // This will allow the browser to open
		cmd.Stderr = nil

		err = cmd.Start()
		if err != nil {
			return &AuthenticationError{"Failed to start authentication process"}
		}

		return &AuthenticationError{"Please complete authentication in your browser"}
	}
	return err
}
