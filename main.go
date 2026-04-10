package main

import (
	"context"
	"log"
	"os"

	"capella-mcp/capella_mcp"
	capella "capella-mcp/httpClient"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	orgID, ok := os.LookupEnv("CBC_ORG_ID")
	if !ok {
		log.Fatal("CBC_ORG_ID environment variable is required")
	}
	apiKey, ok := os.LookupEnv("CBC_API_KEY")
	if !ok {
		log.Fatal("CBC_API_KEY environment variable is required")
	}

	client := capella.NewClient(orgID, apiKey)

	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "couchbase-capella-mcp",
			Version: "1.0.0",
		},
		&mcp.ServerOptions{
			Instructions: "Couchbase Capella MCP server for managing clusters, buckets, and collections via the Capella Management API v4.",
		},
	)

	capella_mcp.RegisterTools(server, client)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
