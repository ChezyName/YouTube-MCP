package mcp

import (
	"context"
	"encoding/json"

	"github.com/ChezyName/YouTube-MCP/competitors"
	"github.com/ChezyName/YouTube-MCP/config"
	"github.com/ChezyName/YouTube-MCP/workspace"
	"github.com/ChezyName/YouTube-MCP/youtube"
	"github.com/invopop/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Helper function that turns Structs into JSON Schema's for MCP to know what tool does
func SchemaFromStruct(v any) map[string]interface{} {
	reflector := &jsonschema.Reflector{
		DoNotReference: true,
	}

	schema := reflector.Reflect(v)
	schema.Type = "object"
	data, _ := json.MarshalIndent(schema, "", "  ")

	var m map[string]interface{}
	json.Unmarshal(data, &m)
	return m
}

var version = "UNKNOWN" // copied from main

func AddTools(server *mcp.Server, ver string) {
	version = ver //copy MCP version

	//Video Stats
	mcp.AddTool(server, &mcp.Tool{
		Name:        "all_videos",
		Title:       "All My Public Videos",
		Description: "[PUBLIC API] Gets all public videos for user along with the data which includes: ID, Title, Description, Thumbnail, PulishedAt",
		InputSchema: SchemaFromStruct(ListVideoParams{}),
	}, ListVideos)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_video",
		Title:       "Video Details",
		Description: "[PUBLIC API] Gets a detailed of a single video with such as: ID, Title, Description, Thumbnail, PulishedAt, Duration, Views, Dislikes, Likes, CommentCount",
		InputSchema: SchemaFromStruct(VideoParams{}),
	}, GetVideo)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_video_comments",
		Title:       "Video Comments",
		Description: "[PUBLIC API] Gets a limited number of coments from a given video, returns the author, text, likecount, publishedat, updatedat, and id of the comment",
		InputSchema: SchemaFromStruct(VideoCommentsParams{}),
	}, GetVideoComments)

	//Channel Stats
	mcp.AddTool(server, &mcp.Tool{
		Name:        "my_channel",
		Title:       "My Channel Data",
		Description: "[PUBLIC API] Gets the users channel with only the public information such as name, handle, bannel, icon, and description.",
		InputSchema: SchemaFromStruct(NoInput{}),
	}, GetChannel)

	//Channel Stats
	mcp.AddTool(server, &mcp.Tool{
		Name:        "channel_by_id",
		Title:       "Get Channel Data",
		Description: "[PUBLIC API] Gets any public channel by ID, returns only the public information such as name, handle, bannel, icon, and description.",
		InputSchema: SchemaFromStruct(ChannelHandle{}),
	}, GetPublicChannel)

	//Analytics from the private youtube-analytics API
	mcp.AddTool(server, &mcp.Tool{
		Name:  "get_channel_analytics",
		Title: "My Channel Analytics Data",
		Description: `[PRIVATE API] Get the users channel Analytics given a start_date and end_date (or range in days), defaults to lifetime
		Returns views, engaged views, watch time, AVD, AVP, premium views, engagement (likes, comments, shares, subscribers gained/lost),
		thumbnail impressions and CTR (from the YouTube Reporting API reach report), cards, playlist adds, subscriber growth, top videos,
		traffic sources, playback locations, subscribed status, content types, geography, devices, age groups, gender, and daily breakdown`,
		InputSchema: SchemaFromStruct(ChannelAnalyticsParams{}),
	}, GetChannelAnalytics)

	mcp.AddTool(server, &mcp.Tool{
		Name:  "get_video_analytics",
		Title: "Video Analytics Data",
		Description: `[PRIVATE API] Get the users Video Analytics given a video_id, start_date and end_date (or range in days), defaults to last 90 days,
		Returns views, engaged views, watch time, AVD, AVP, premium views, likes, dislikes, comments, shares, subscribers gained/lost,
		thumbnail impressions and CTR (from the YouTube Reporting API reach report), cards, playlist adds, subscriber growth,
		traffic sources, playback locations, subscribed status, content types, retention graph, drop points, geography,
		devices, age groups, gender, and daily breakdown`,
		InputSchema: SchemaFromStruct(VideoAnalyticsParams{}),
	}, GetVideoAnalytics)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_video_transcript",
		Title:       "Video Transcript",
		Description: "[PUBLIC API] Returns a structured list of the video transcript",
		InputSchema: SchemaFromStruct(VideoParams{}),
	}, GetVideoTranscript)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_top_videos",
		Title:       "Top Videos",
		Description: "[PUBLIC API] Returns a list of the top videos given a date range. Defaults to lifetime and top 10. Details show the public basic data such as name, description, and likes.",
		InputSchema: SchemaFromStruct(TopVideosParams{}),
	}, GetTopVideos)

	mcp.AddTool(server, &mcp.Tool{
		Name:  "search_video",
		Title: "Video Search",
		Description: `[PUBLIC API] Returns a detailed or basic list of videos found when searching for them.
		Basic: ID, Title, Description, Thumbnail, PulishedAt
		Detailed: ID, Title, Description, Thumbnail, PulishedAt, Duration, Views, Dislikes, Likes, CommentCount`,
		InputSchema: SchemaFromStruct(VideoSearchParams{}),
	}, SearchForVideo)

	//Auth Check / Test Tools
	mcp.AddTool(server, &mcp.Tool{
		Name:  "mcp_check",
		Title: "MCP Validation Check",
		Description: `Checks if the Program is running correctly. Verifies YouTube Data API, Analytics API, Reporting API, Competitors, Workspace, and ChannelHandle are all valid.
		It also gives the state of the Reporting API and the state of the current repport being fetched`,
		InputSchema: SchemaFromStruct(NoInput{}),
	}, ProgramCheck)

	//Competitors - only if config allows it
	if competitors.IsCompetitorsEnabled() {
		mcp.AddTool(server, &mcp.Tool{
			Name:        "competitors_list",
			Title:       "Get Competitors",
			Description: "Returns a list of Competitors written by the User, or an AI",
			InputSchema: SchemaFromStruct(NoInput{}),
		}, GetCompetitorsList)

		mcp.AddTool(server, &mcp.Tool{
			Name:        "add_competitor",
			Title:       "Add Competitor",
			Description: "Adds a Competitor to the list of competitors for the user",
			InputSchema: SchemaFromStruct(CompetitorInput{}),
		}, AddCompetitor)

		mcp.AddTool(server, &mcp.Tool{
			Name:        "remove_competitor",
			Title:       "Remove Competitor",
			Description: "Removes a Competitor to the list of competitors for the user",
			InputSchema: SchemaFromStruct(CompetitorRemoveInput{}),
		}, RemoveCompetitor)
	}

	//Workspace - only if config allows it
	if workspace.IsWorkspaceEnabled() {
		mcp.AddTool(server, &mcp.Tool{
			Name:        "get_goals",
			Title:       "Get Goals For Year",
			Description: "Returns the goals set for the specified year",
			InputSchema: SchemaFromStruct(YearInput{}),
		}, GetGoals)

		mcp.AddTool(server, &mcp.Tool{
			Name:        "set_goal",
			Title:       "Set Goal",
			Description: "Creates or updates a goal for the specified year. Use goal_key 'subscribers' or 'views' for the built-in integer goals, or any other key for a custom goal. At least one of goal_value or goal_reached must be provided.",
			InputSchema: SchemaFromStruct(SetGoalInput{}),
		}, SetGoal)

		mcp.AddTool(server, &mcp.Tool{
			Name:        "get_video_plan",
			Title:       "Get Video Plan",
			Description: "Returns a video plan for the specified year and video name",
			InputSchema: SchemaFromStruct(GetVideoPlanInput{}),
		}, GetVideoPlan)

		mcp.AddTool(server, &mcp.Tool{
			Name:        "set_video_plan",
			Title:       "Set Video Plan",
			Description: "Creates or updates a video plan for the specified year and video name",
			InputSchema: SchemaFromStruct(SetVideoPlanInput{}),
		}, SetVideoPlan)

		mcp.AddTool(server, &mcp.Tool{
			Name:        "get_video_plans_by_year",
			Title:       "Get Video Plans By Year",
			Description: "Returns the number and names of video plans for the specified year",
			InputSchema: SchemaFromStruct(GetVideoPlansByYearInput{}),
		}, GetVideoPlansByYear)
	}
}

// Checks if the program is running correctly
func ProgramCheck(ctx context.Context, req *mcp.CallToolRequest, input interface{}) (
	*mcp.CallToolResult,
	MCPCheckResult,
	error,
) {
	return nil, MCPCheckResult{
		IsAuthenticatedAnalytics: youtube.AuthCheck(),
		IsAuthenticatedData:      youtube.APICheck(),
		IsAuthenticatedReporting: youtube.ReportingCheck(),
		ReportingStatus:          youtube.GetReportingStatus(),
		ChannelHandle:            config.GetConfig().ChannelHandle,
		CompetitorsEnabled:       config.GetConfig().Competitors,
		WorkspaceEnabled:         config.GetConfig().Workspace,
		Version:                  version,
	}, nil
}
