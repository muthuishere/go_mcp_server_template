package mcpbuilder

import (
	"github.com/mark3labs/mcp-go/mcp"
)

// CreateResponse creates a successful CallToolResult with the given result data
func CreateResponse(result interface{}) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: result.(string),
			},
		},
		IsError: false,
	}
}

// CreateErrorResponse creates an error CallToolResult with the given error message
func CreateErrorResponse(errorMsg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: errorMsg,
			},
		},
		IsError: true,
	}
}
