package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ChezyName/YouTube-MCP/competitors"
	"github.com/ChezyName/YouTube-MCP/config"
	youtubemcp "github.com/ChezyName/YouTube-MCP/mcp"
	"github.com/ChezyName/YouTube-MCP/youtube"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var Version = "UNKNOWN" // default if not built with ldflags

func init() {
	config.LoadConfig()

	//init competitors if allowed
	if competitors.IsCompetitorsEnabled() {
		competitors.GetCompetitors() //loads the file
	}
}

func main() {
	//return version upon `./YouTube-MCP -v`
	if len(os.Args) > 1 && (os.Args[1] == "-v" || os.Args[1] == "-version") {
		fmt.Println(Version)
		os.Exit(0)
	}

	// Create a server with a single tool.
	server := mcp.NewServer(&mcp.Implementation{
		Name:       "YouTube MCP",
		Title:      "YouTube MCP",
		Version:    Version,
		WebsiteURL: "https://github.com/ChezyName/YouTube-MCP",
	}, nil)

	youtubemcp.AddTools(server, Version)

	go func() {
		now := time.Now()
		log.Printf("Running first YouTube Reach Report at %s (%s)", now.Format("15:04:05"), now.Format("3:04pm"))
		if err := youtube.RefreshReachCache(context.Background()); err != nil {
			log.Printf("YouTube reach report refresh failed: %v", err)
		}
	}()

	// Run the server over stdin/stdout, until the client disconnects.
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
