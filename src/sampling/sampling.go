package sampling

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// CreateSamplingRequest sends a sampling request with the given prompt and returns the text response
func CreateSamplingRequest(ctx context.Context, prompt string) (string, error) {
	slog.Info("Creating sampling request", "prompt", prompt)

	// Get the server from context
	mcpServer := server.ServerFromContext(ctx)
	if mcpServer == nil {
		return "", fmt.Errorf("MCP server not available in context")
	}

	// Create a timeout context for the sampling request
	samplingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Create sampling request
	samplingRequest := mcp.CreateMessageRequest{
		CreateMessageParams: mcp.CreateMessageParams{
			Messages: []mcp.SamplingMessage{
				{
					Role: mcp.RoleUser,
					Content: mcp.TextContent{
						Type: "text",
						Text: prompt,
					},
				},
			},
			MaxTokens:   100,
			Temperature: 0.3, // Lower temperature for more consistent responses
		},
	}

	slog.Info("Sending sampling request", "prompt", prompt, "timeout", "10s")

	// Send sampling request using the server's RequestSampling method with timeout
	result, err := mcpServer.RequestSampling(samplingCtx, samplingRequest)
	if err != nil {
		slog.Warn("Sampling request failed", "prompt", prompt, "error", err)
		return "", fmt.Errorf("sampling request failed: %w", err)
	}

	// If we got a result, extract the text content
	if result != nil {
		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		slog.Info("Sampling response received", "prompt", prompt, "result_json", string(resultJSON))

		// Try to extract from result.Content
		if result.Content != nil {
			// First try as TextContent
			if textContent, ok := result.Content.(mcp.TextContent); ok {
				slog.Info("Received text via sampling (TextContent)", "prompt", prompt, "text", textContent.Text)
				return textContent.Text, nil
			}

			// If it's a map[string]interface{}, extract the "text" field
			if contentMap, ok := result.Content.(map[string]interface{}); ok {
				if textValue, exists := contentMap["text"]; exists {
					if textStr, ok := textValue.(string); ok {
						slog.Info("Received text via sampling (map)", "prompt", prompt, "text", textStr)
						return textStr, nil
					}
				}
			}

			// Log what we actually got for debugging
			slog.Info("Content structure debug", "prompt", prompt, "content_type", fmt.Sprintf("%T", result.Content), "content", result.Content)
		}
	}

	slog.Warn("No valid response received from sampling", "prompt", prompt)
	return "", fmt.Errorf("no valid response received from sampling")
}
