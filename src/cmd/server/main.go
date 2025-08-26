package main

import (
	"fmt"
	"go_mcp_server/src/config"
	"go_mcp_server/src/tools"
	"go_mcp_server/src/transport"
	"go_mcp_server/src/transport/sse"
	"go_mcp_server/src/transport/stdio"
	"go_mcp_server/src/transport/streaming"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/mark3labs/mcp-go/server"
)

// initLogger sets up structured logging with the configured log level
func initLogger() {

	// Get log level from config
	logMode := strings.ToLower(config.GetLogMode())

	// Set the log le
	var level slog.Level
	switch logMode {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo // default to info if config is invalid
	}

	// Determine the log output destination
	var logWriter = os.Stdout
	if config.GetLogTo() == "file" {
		logPath := config.GetLogFilePath()
		// Ensure log directory exists
		if err := os.MkdirAll(filepath.Dir(logPath), 0755); err != nil {
			slog.Error("Failed to create log directory", "error", err)
			return
		}
		// Open log file
		file, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			slog.Error("Failed to open log file", "error", err)
			return
		}
		logWriter = file
	}

	// Create a new logger with the configured level and output
	logger := slog.New(slog.NewTextHandler(logWriter, &slog.HandlerOptions{
		Level: level,
	}))

	// Set as default logger
	slog.SetDefault(logger)
}

func main() {
	// Check if any arguments were provided
	var command string
	if len(os.Args) < 2 {
		command = "start" // Default command if none provided
	} else {
		command = strings.ToLower(os.Args[1])
	}

	//replace - to ""
	command = strings.ReplaceAll(command, "-", "")

	switch command {
	//case "install":
	//	appmanage.HandleInstall()
	//case "uninstall":
	//	appmanage.HandleUninstall()
	//case "start":
	//	handleStart()
	//case "stop":
	//	appmanage.HandleStop()
	//case "help":
	//	handleHelp()
	//
	default:
		handleStart()
	}
}

func handleHelp() {
	fmt.Println("Usage: program [install|uninstall|start|stop]")
	fmt.Println("Commands:")
	fmt.Println("  install   - Install the application")
	fmt.Println("  uninstall - Uninstall the application")
	fmt.Println("  start     - Start the application service")
	fmt.Println("  stop     - Stop the application service")

}

func handleStart() {
	// Get transport type first to determine logging behavior
	transportType := config.GetTransportType()

	// Initialize logger
	initLogger()

	slog.Info("Starting MCP Server", "transport", transportType)

	// Create a new MCP server
	s := server.NewMCPServer(
		"Demo 🚀",
		"1.0.0",
		server.WithToolCapabilities(true),
	)

	// Enable sampling capability
	s.EnableSampling()

	// Initialize tools
	_, err := tools.NewHelloToolService(s)
	if err != nil {
		slog.Error("Failed to initialize Hello tool service", "error", err)
		// Only print to console if not using stdio transport
		if transportType != "stdio" {
			fmt.Printf("Tool initialization error: %v\n", err)
		}
		os.Exit(1)
	}

	// Initialize stock tool
	_, err = tools.NewStockToolService(s)
	if err != nil {
		slog.Error("Failed to initialize Stock tool service", "error", err)
		// Only print to console if not using stdio transport
		if transportType != "stdio" {
			fmt.Printf("Stock tool initialization error: %v\n", err)
		}
		os.Exit(1)
	}

	slog.Info("Tools initialized successfully")

	// Create transport based on configuration
	mcpTransport := GetTransport(transportType)

	// Start the server with the selected transport
	if err := mcpTransport.Serve(s); err != nil {
		slog.Error("Server error", "error", err)
		// Only print to console if not using stdio transport
		if transportType != "stdio" {
			fmt.Printf("Server error: %v\n", err)
		}
		os.Exit(1)
	}
}

func GetTransport(transportType string) transport.Transport {
	var mcpTransport transport.Transport
	switch transportType {
	case "stdio":
		mcpTransport = stdio.NewStdioTransport()
	case "sse":
		mcpTransport = sse.NewSSETransport()
	case "streaming":
		mcpTransport = streaming.NewStreamingTransport()
	default:
		slog.Warn("Unknown transport type, defaulting to stdio", "type", transportType)
		mcpTransport = stdio.NewStdioTransport()
	}
	return mcpTransport
}
