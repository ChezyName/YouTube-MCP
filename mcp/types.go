package mcp

import (
	"github.com/ChezyName/YouTube-MCP/competitors"
	"github.com/ChezyName/YouTube-MCP/youtube"
)

type NoInput struct{} //Used for Tools that require no input

type VideoList struct {
	Length int             `json:"length" jsonschema:"The number of videos"`
	Videos []youtube.Video `json:"videos" jsonschema:"The videos"`
}

type VideoParams struct {
	ID string `json:"id" jsonschema:"YouTube video ID"`
}

type TopVideosParams struct {
	Range         *youtube.Range     `json:"range,omitempty" jsonschema:"Optional: Date range in 'YYYY-MM-DD/YYYY-MM-DD' format, 'lifetime', or number of days (e.g. '28'). Defaults to lifetime."`
	Limit         *int               `json:"limit,omitempty" jsonschema:"The max number of videos to return"`
	VideoDetails  bool               `json:"details" jsonschema:"Boolean which dictates grabbing the video details"`
	VideoType     *youtube.VideoType `json:"content_type,omitempty" jsonschema:"The type of content: 'long'/'longform'/'video'/'long-form', 'short'/'shorts'/'shortform'/'short-form', or 'both'/'all', defaults to both"`
	ChannelHandle string             `json:"channel_handle,omitempty" jsonschema:"Optional: Channel Handle, for example '@user', defaults to self / user defined in config"`
}

type VideoCommentsParams struct {
	ID    string `json:"id" jsonschema:"YouTube video ID"`
	Limit *int   `json:"limit,omitempty" jsonschema:"The max number of comments loaded. default=20"`
}

type ChannelHandle struct {
	Handle string `json:"channel_handle,omitempty" jsonschema:"Required: Channel Handle, for example '@user'"`
}

type ChannelAnalyticsParams struct {
	Range *youtube.Range `json:"range,omitempty" jsonschema:"Optional: Date range in 'YYYY-MM-DD/YYYY-MM-DD' format, 'lifetime', or number of days (e.g. '28'). Defaults to 30 days."`
}

type VideoAnalyticsParams struct {
	ID    string         `json:"id" jsonschema:"YouTube video ID"`
	Range *youtube.Range `json:"range,omitempty" jsonschema:"Optional: Date range in 'YYYY-MM-DD/YYYY-MM-DD' format, 'lifetime', or number of days (e.g. '28'). Defaults to 30 days."`
}

type ListVideoParams struct {
	VideoType *youtube.VideoType `json:"content_type,omitempty" jsonschema:"The type of content: 'long'/'longform'/'video'/'long-form', 'short'/'shorts'/'shortform'/'short-form', or 'both'/'all', defaults to both"`
}

type VideoSearchParams struct {
	Query        string `json:"query" jsonschema:"The query string that it uses to search for videos"`
	Limit        *int   `json:"limit,omitempty" jsonschema:"The max number of comments loaded. default=20"`
	VideoDetails bool   `json:"details" jsonschema:"Boolean which dictates grabbing the video details"`
	SearchSelf   bool   `json:"search_self" jsonschema:"Boolean which dictates if search is self-channel, or all of youtube"`
}

type VideoSearchOutput struct {
	Videos         []*youtube.Video       `json:"videos" jsonschema:"The found videos"`
	VideosDetailed []*youtube.VideoDetail `json:"videos_detailed" jsonschema:"The found videos with details"`
}

type TranscriptSnippet struct {
	Text     string  `json:"text"`
	Start    float64 `json:"start"`
	Duration float64 `json:"duration"`
}

type Transcript struct {
	Snippets     []TranscriptSnippet `json:"snippets"`
	Language     string              `json:"language"`
	LanguageCode string              `json:"language_code"`
}

type TopVideos struct {
	Count        int                    `json:"count" jsonschema:"The number of videos found"`
	Videos       []string               `json:"videos" jsonschema:"The video IDs"`
	Details      bool                   `json:"details" jsonschema:"If video details are avalable"`
	VideoDetails []*youtube.VideoDetail `json:"video_details" jsonschema:"The detailed list of top x videos"`
}

type MCPCheckResult struct {
	IsAuthenticatedAnalytics bool                    `json:"authenticated_analytics" jsonschema:"If the Private Analytics Data is Authenticated"`
	IsAuthenticatedData      bool                    `json:"authenticated_data" jsonschema:"If the Public Data API v3 is Authenticated"`
	IsAuthenticatedReporting bool                    `json:"authenticated_reporting" jsonschema:"If the Reporting API v3 is Authenticated"`
	ReportingStatus          youtube.ReportingStatus `json:"reporting_status" jsonschema:"The reach report refresh state for the Reporting API"`
	ChannelHandle            string                  `json:"channel_handle" jsonschema:"If this is empty, user must setup channel handle in config.json"`
	CompetitorsEnabled       bool                    `json:"competitors_enabled" jsonschema:"Weather or not the user has competitors enabled, if disabled and user wants to enable it, must edit config.json and restart MCP server"`
	WorkspaceEnabled         bool                    `json:"workspace_enabled" jsonschema:"Weather or not the user has workspace enabled, if disabled and user wants to enable it, must edit config.json and restart MCP server"`
	Version                  string                  `json:"mcp_version" jsonschema:"The current version of the MCP"`
}

type GetCompetitorsListOutput struct {
	Competitors []competitors.Competitor `json:"competitors" jsonschema:"The list of competitors"`
}

type CompetitorInput struct {
	Name string    `json:"name" jsonschema:"The channel handle of this user"`
	Tags *[]string `json:"tags,omitempty" jsonschema:"Any tags associated for the user, typically what this channel uploads"`
}

type CompetitorRemoveInput struct {
	Name string `json:"name" jsonschema:"The channel handle of this user"`
}

// used for all the data retrieval from worksapce
type YearInput struct {
	Year string `json:"year" jsonschema:"a selected year spanning from 1900 to 2099, Any year outside of this is rejected"`
}

type SetGoalInput struct {
	Year        string `json:"year" jsonschema:"a selected year spanning from 1900 to 2099, Any year outside of this is rejected"`
	GoalKey     string `json:"goal_key" jsonschema:"The key or ID of the goal, 'subscribers' for subscriber goal, 'views' for view goal (both of these are internal goals)"`
	GoalValue   string `json:"goal_value,omitempty" jsonschema:"The value of the goal (subscriber and views should be integers, custom goals uses this field as a description, requirement, and/or other relevent data for the goal)"`
	GoalReached *bool  `json:"goal_reached,omitempty" jsonschema:"Whether or not the goal was reached"`
}

type GetVideoPlanInput struct {
	Year      string `json:"year" jsonschema:"a selected year spanning from 1900 to 2099, Any year outside of this is rejected"`
	VideoName string `json:"video_name" jsonschema:"The name of the video plan, used to build the file name"`
}

type SetVideoPlanInput struct {
	Year        string   `json:"year" jsonschema:"a selected year spanning from 1900 to 2099, Any year outside of this is rejected"`
	VideoName   string   `json:"video_name" jsonschema:"The name of the video plan, used to build the file name"`
	VideoTitle  string   `json:"video_title" jsonschema:"The title of the video"`
	Description string   `json:"description" jsonschema:"The description of the video"`
	Notes       []string `json:"notes,omitempty" jsonschema:"Notes for the video plan"`
}

type GetVideoPlansByYearInput struct {
	Year string `json:"year" jsonschema:"a selected year spanning from 1900 to 2099, Any year outside of this is rejected"`
}
