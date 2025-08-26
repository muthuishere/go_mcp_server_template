package tools

import (
	"context"
	"fmt"
	"log/slog"

	"go_mcp_server/src/mcpbuilder"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// HelloToolService manages the hello tool functionality
type HelloToolService struct {
	server *server.MCPServer
}

// NewHelloToolService creates a new HelloToolService instance and initializes it
func NewHelloToolService(s *server.MCPServer) (*HelloToolService, error) {
	service := &HelloToolService{
		server: s,
	}

	// Initialize the service
	if err := service.initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize hello tool service: %w", err)
	}

	return service, nil
}

// initialize sets up the hello tool and its handler
func (h *HelloToolService) initialize() error {
	slog.Info("Initializing Hello Tool Service")

	// Add tool
	tool := mcp.NewTool("hello_world",
		mcp.WithDescription("Say hello to someone"),
		mcp.WithString("name",
			mcp.Required(),
			mcp.Description("Name of the person to greet"),
		),
	)

	// Add tool handler
	h.server.AddTool(tool, h.helloHandler)

	slog.Info("Hello tool registered successfully")
	return nil
}

// helloHandler handles the hello_world tool execution
func (h *HelloToolService) helloHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	slog.Info("Hello tool called", "arguments", request.Params.Arguments)

	// Extract the arguments safely
	arguments, ok := request.Params.Arguments.(map[string]interface{})
	if !ok {
		return mcpbuilder.CreateErrorResponse("Invalid arguments format"), nil
	}

	// Extract the name parameter
	nameValue, exists := arguments["name"]
	if !exists {
		return mcpbuilder.CreateErrorResponse("Name parameter is required"), nil
	}

	name, ok := nameValue.(string)
	if !ok {
		return mcpbuilder.CreateErrorResponse("Name parameter must be a string"), nil
	}

	// Create the greeting message
	greeting := fmt.Sprintf("Hello, %s! 👋", name)

	slog.Info("Generated greeting", "message", greeting)

	// Return the result using mcpbuilder package functions
	return mcpbuilder.CreateResponse(greeting), nil
}
