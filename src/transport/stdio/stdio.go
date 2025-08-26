package stdio

import (
	"fmt"
	"go_mcp_server/src/transport"
	"log/slog"

	"github.com/mark3labs/mcp-go/server"
)

// StdioTransport implements the Transport interface for stdio communication
type StdioTransport struct{}

// NewStdioTransport creates a new stdio transport instance
func NewStdioTransport() transport.Transport {
	return &StdioTransport{}
}

// Serve implements the Transport interface for stdio
func (t *StdioTransport) Serve(s *server.MCPServer) error {
	slog.Info("Starting stdio transport")

	if err := server.ServeStdio(s); err != nil {
		return fmt.Errorf("stdio server error: %w", err)
	}
	return nil
}
