package mcp

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/ChezyName/YouTube-MCP/workspace"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func GetGoals(ctx context.Context, req *mcp.CallToolRequest, input YearInput) (
	*mcp.CallToolResult,
	workspace.Goals,
	error,
) {
	goal, err := workspace.GetGoal(input.Year)
	return nil, goal, err
}

func SetGoal(ctx context.Context, req *mcp.CallToolRequest, input SetGoalInput) (
	*mcp.CallToolResult,
	workspace.Goals,
	error,
) {
	goal, err := workspace.GetGoal(input.Year)
	if err != nil {
		return nil, goal, err
	}

	key := strings.TrimSpace(input.GoalKey)
	if key == "" {
		return nil, goal, fmt.Errorf("goal_key cannot be empty")
	}

	if input.GoalValue == "" && input.GoalReached == nil {
		return nil, goal, fmt.Errorf("goal_value and goal_reached cannot both be empty")
	}

	reached := input.GoalReached != nil && *input.GoalReached

	switch strings.ToLower(key) {
	case "subscribers", "views":
		if input.GoalValue != "" {
			value, err := strconv.Atoi(strings.TrimSpace(input.GoalValue))
			if err != nil {
				return nil, goal, fmt.Errorf("goal_value for %q must be an integer: %w", key, err)
			}

			if strings.EqualFold(key, "subscribers") {
				goal.SubscriberGoal.GoalValue = value
			} else {
				goal.ViewsGoal.GoalValue = value
			}
		}

		if strings.EqualFold(key, "subscribers") {
			goal.SubscriberGoal.GoalReached = reached
		} else {
			goal.ViewsGoal.GoalReached = reached
		}

	default:
		if goal.CustomGoals == nil {
			goal.CustomGoals = make(map[string]workspace.CustomGoal)
		}

		custom := goal.CustomGoals[key]
		if input.GoalValue != "" {
			custom.GoalDescription = input.GoalValue
		}
		custom.GoalReached = reached
		goal.CustomGoals[key] = custom
	}

	if err := workspace.SetGoal(input.Year, goal); err != nil {
		return nil, goal, err
	}

	return nil, goal, nil
}

func GetVideoPlan(ctx context.Context, req *mcp.CallToolRequest, input GetVideoPlanInput) (
	*mcp.CallToolResult,
	workspace.VideoPlan,
	error,
) {
	if strings.TrimSpace(input.VideoName) == "" {
		return nil, workspace.VideoPlan{}, fmt.Errorf("video_name cannot be empty")
	}

	plan, err := workspace.GetVideoPlan(input.Year, input.VideoName)
	return nil, plan, err
}

func SetVideoPlan(ctx context.Context, req *mcp.CallToolRequest, input SetVideoPlanInput) (
	*mcp.CallToolResult,
	workspace.VideoPlan,
	error,
) {
	if strings.TrimSpace(input.VideoName) == "" {
		return nil, workspace.VideoPlan{}, fmt.Errorf("video_name cannot be empty")
	}

	notes := input.Notes
	if notes == nil {
		notes = []string{}
	}

	plan := workspace.VideoPlan{
		VideoTitle:  input.VideoTitle,
		Description: input.Description,
		Notes:       notes,
	}

	if err := workspace.SetVideoPlan(input.Year, input.VideoName, plan); err != nil {
		return nil, plan, err
	}

	return nil, plan, nil
}

func GetVideoPlansByYear(ctx context.Context, req *mcp.CallToolRequest, input GetVideoPlansByYearInput) (
	*mcp.CallToolResult,
	workspace.VideoPlansByYear,
	error,
) {
	plans, err := workspace.GetVideoPlansByYear(input.Year)
	return nil, plans, err
}
