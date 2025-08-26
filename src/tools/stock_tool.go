package tools

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand"

	"go_mcp_server/src/mcpbuilder"
	"go_mcp_server/src/sampling"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// StockToolService manages the stock price tool functionality
type StockToolService struct {
	server *server.MCPServer
}

// NewStockToolService creates a new StockToolService instance and initializes it
func NewStockToolService(s *server.MCPServer) (*StockToolService, error) {
	service := &StockToolService{
		server: s,
	}

	// Initialize the service
	if err := service.initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize stock tool service: %w", err)
	}

	return service, nil
}

// initialize sets up the stock price tool and its handler
func (sts *StockToolService) initialize() error {
	slog.Info("Initializing Stock Tool Service")

	// Add stock price tool
	tool := mcp.NewTool("get_stock_price",
		mcp.WithDescription("Get stock price for a given symbol and identify the company name using AI sampling"),
		mcp.WithString("symbol",
			mcp.Required(),
			mcp.Description("Stock symbol (e.g., AAPL, GOOGL, MSFT)"),
		),
	)

	// Add tool handler
	sts.server.AddTool(tool, sts.stockPriceHandler)

	slog.Info("Stock price tool registered successfully")
	return nil
}

// stockPriceHandler handles the get_stock_price tool execution
func (sts *StockToolService) stockPriceHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	slog.Info("Stock price tool called", "arguments", request.Params.Arguments)

	// Extract the arguments safely
	arguments, ok := request.Params.Arguments.(map[string]interface{})
	if !ok {
		return mcpbuilder.CreateErrorResponse("Invalid arguments format"), nil
	}

	// Extract the symbol parameter
	symbolValue, exists := arguments["symbol"]
	if !exists {
		return mcpbuilder.CreateErrorResponse("Symbol parameter is required"), nil
	}

	symbol, ok := symbolValue.(string)
	if !ok {
		return mcpbuilder.CreateErrorResponse("Symbol parameter must be a string"), nil
	}

	// Generate a random stock price between $10 and $500
	stockPrice := 10.00 + rand.Float64()*(500.00-10.00)

	slog.Info("Generated random stock price", "symbol", symbol, "price", stockPrice)

	// Use sampling to get the company name for the stock symbol
	companyName, err := sts.getCompanyNameViaSampling(ctx, symbol)
	if err != nil {
		slog.Warn("Failed to get company name via sampling, using fallback", "symbol", symbol, "error", err)
		companyName = fmt.Sprintf("Company for %s", symbol) // Simple fallback
	}

	// Create the response message
	result := fmt.Sprintf("Stock: %s (%s)\nPrice: $%.2f\nNote: This is a randomly generated price for demonstration purposes.",
		symbol, companyName, stockPrice)

	slog.Info("Stock price result generated", "symbol", symbol, "price", stockPrice, "company", companyName)

	// Return the result using mcpbuilder package functions
	return mcpbuilder.CreateResponse(result), nil
}

// getCompanyNameViaSampling uses MCP sampling to ask an LLM for the company name
func (sts *StockToolService) getCompanyNameViaSampling(ctx context.Context, symbol string) (string, error) {
	slog.Info("Using sampling to get company name", "symbol", symbol)

	// Create the prompt for the sampling request
	prompt := fmt.Sprintf("What is the full company name for the stock symbol '%s'? Please provide only the company name, nothing else.", symbol)

	// Use the sampling module to get the response
	return sampling.CreateSamplingRequest(ctx, prompt)
}
