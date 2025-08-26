package streaming

import (
	"fmt"
	"go_mcp_server/src/config"
	"go_mcp_server/src/transport"
	"log/slog"

	"github.com/mark3labs/mcp-go/server"
)

// StreamingTransport implements the Transport interface for streaming communication
// This uses the StreamableHTTP transport from mcp-go which provides HTTP-based streaming
type StreamingTransport struct {
	config config.StreamingConfig
}

// NewStreamingTransport creates a new streaming transport instance using configuration
func NewStreamingTransport() transport.Transport {
	return &StreamingTransport{
		config: config.GetStreamingConfig(),
	}
}

// Serve implements the Transport interface for streaming using StreamableHTTP
func (t *StreamingTransport) Serve(s *server.MCPServer) error {
	slog.Info("Starting streaming transport",
		"host", t.config.Host,
		"port", t.config.Port,
		"protocol", t.config.Protocol,
		"buffer_size", t.config.BufferSize)

	address := fmt.Sprintf("%s:%d", t.config.Host, t.config.Port)
	slog.Info("Starting StreamableHTTP server", "address", address)

	// Create StreamableHTTP server with configuration options
	httpServer := server.NewStreamableHTTPServer(s,
		server.WithEndpointPath("/mcp"),
		server.WithHeartbeatInterval(0), // Disable heartbeats by default
		server.WithStateLess(false),     // Enable session management
	)

	// Start the server on the configured address
	slog.Info("StreamableHTTP server starting", "endpoint", fmt.Sprintf("http://%s/mcp", address))
	return httpServer.Start(fmt.Sprintf(":%d", t.config.Port))
}
