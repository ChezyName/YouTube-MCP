package mcp

import (
	"context"

	"github.com/ChezyName/YouTube-MCP/competitors"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func GetCompetitorsList(ctx context.Context, req *mcp.CallToolRequest, input interface{}) (
	*mcp.CallToolResult,
	GetCompetitorsListOutput,
	error,
) {
	data, err := competitors.GetCompetitors()
	return nil, GetCompetitorsListOutput{Competitors: data}, err
}

func AddCompetitor(ctx context.Context, req *mcp.CallToolRequest, input CompetitorInput) (
	*mcp.CallToolResult,
	interface{},
	error,
) {
	var tags = []string{}
	if input.Tags != nil {
		tags = *input.Tags
	}
	err := competitors.AddCompetitor(input.Name, tags)
	return nil, nil, err
}

func RemoveCompetitor(ctx context.Context, req *mcp.CallToolRequest, input CompetitorRemoveInput) (
	*mcp.CallToolResult,
	interface{},
	error,
) {
	err := competitors.RemoveCompetitor(input.Name)
	return nil, nil, err
}
