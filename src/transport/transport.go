package transport

import "github.com/mark3labs/mcp-go/server"

// Transport defines the interface for MCP server transport implementations
type Transport interface {
	// Serve starts the transport and serves the MCP server
	// Returns an error if the transport fails to start or encounters an error during operation
	Serve(server *server.MCPServer) error
}
