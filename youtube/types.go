package youtube

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type VideoType string

const (
	Longform    VideoType = "video"
	Short       VideoType = "short"
	Both        VideoType = "both"
	DefaultType VideoType = Both

	//Custom type only used if errors
	Unknown VideoType = "unknown"
)

var videoTypeAliases = map[string]VideoType{
	// longform
	"long":      Longform,
	"longform":  Longform,
	"long-form": Longform,
	"video":     Longform,

	// shortform
	"short":      Short,
	"shorts":     Short,
	"shortform":  Short,
	"short-form": Short,

	// both
	"both": Both,
	"all":  Both,
}

// UnmarshalJSON accepts friendly aliases such as "long" or "shorts" and
// normalizes them to the canonical VideoType values.
func (v *VideoType) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	normalized, ok := videoTypeAliases[strings.ToLower(strings.TrimSpace(raw))]
	if !ok {
		return fmt.Errorf("invalid content_type %q: use long/longform/video/long-form, short/shorts/shortform/short-form, or both", raw)
	}

	*v = normalized
	return nil
}

// GetType returns the value or the default if nil
func (v *VideoType) GetType() VideoType {
	if v == nil {
		return DefaultType
	}

	raw := strings.ToLower(strings.TrimSpace(string(*v)))
	if raw == "" {
		return DefaultType
	}
	if normalized, ok := videoTypeAliases[raw]; ok {
		return normalized
	}
	return *v
}

func (v VideoType) Ptr() *VideoType {
	return &v
}

type VideoDislike struct {
	Likes       int     `json:"likes"`
	Dislikes    int     `json:"dislikes"`
	RawLikes    int     `json:"rawLikes"`
	RawDislikes int     `json:"rawDislikes"`
	Rating      float64 `json:"rating"`
	ViewCount   int     `json:"viewCount"`
	Deleted     bool    `json:"deleted"`
}

type Video struct {
	ID          string    `json:"id" jsonschema:"The unique ID of the video"`
	Title       string    `json:"title" jsonschema:"The title of the video"`
	Description string    `json:"description" jsonschema:"The description of the video"`
	PublishedAt string    `json:"published_at" jsonschema:"The time in which the vieo was published"`
	Thumbnail   string    `json:"thumbnail" jsonschema:"The thumbnail url of the video"`
	Type        VideoType `json:"content_type" jsonschema:"weather the content is longform or shortform"`
}

type VideoDetail struct {
	ID           string    `json:"id" jsonschema:"The unique ID of the video"`
	Title        string    `json:"title" jsonschema:"The title of the video"`
	Description  string    `json:"description" jsonschema:"The description of the video"`
	PublishedAt  string    `json:"published_at" jsonschema:"The time in which the vieo was published"`
	Thumbnail    string    `json:"thumbnail" jsonschema:"The thumbnail url of the video"`
	Duration     string    `json:"duration" jsonschema:"The duration of the video"`
	ViewCount    uint64    `json:"view_count" jsonschema:"The number of video views over the video's lifetime"`
	DislikeCount uint64    `json:"dislike_count" jsonschema:"The number of dislikes over the video's lifetime (using return YouTube Dislikes)"`
	LikeCount    uint64    `json:"like_count" jsonschema:"The number of likes over the video's lifetime"`
	CommentCount uint64    `json:"comment_count" jsonschema:"The number of comments over the video's lifetime"`
	Type         VideoType `json:"content_type" jsonschema:"weather the content is longform or shortform"`
}
type DateRange struct {
	Start string `json:"start" jsonschema:"start date"`
	End   string `json:"end" jsonschema:"end date"`
}

type OverviewStats struct {
	Views             float64 `json:"views" jsonschema:"Video views"`
	EngagedViews      float64 `json:"engaged_views" jsonschema:"Views that passed the first frame / engaged views"`
	WatchTimeHours    float64 `json:"watch_time_hours" jsonschema:"Video watch time in hours"`
	AVD               float64 `json:"avg_view_duration_seconds" jsonschema:"Video average view duration"`
	AVP               float64 `json:"avg_view_percentage" jsonschema:"Video average view percentage"`
	PremiumViews      float64 `json:"premium_views" jsonschema:"Views from YouTube Premium members"`
	PremiumWatchHours float64 `json:"premium_watch_time_hours" jsonschema:"Watch time in hours from YouTube Premium members"`
}

type EngagementStats struct {
	Likes           float64 `json:"likes" jsonschema:"Video likes"`
	Dislikes        float64 `json:"dislikes" jsonschema:"Dislikes for the selected date range from the YouTube Analytics API"`
	Comments        float64 `json:"comments" jsonschema:"Number of Video Comments"`
	Shares          float64 `json:"shares" jsonschema:"Number of Video Shares"`
	Subscribers     float64 `json:"subscribers_gained" jsonschema:"Number of Subscribers Gained on this Video"`
	SubscribersLost float64 `json:"subscribers_lost" jsonschema:"Number of Subscribers Lost on this Video"`
}

type CardStats struct {
	Impressions       float64 `json:"impressions" jsonschema:"Number of card impressions"`
	Clicks            float64 `json:"clicks" jsonschema:"Number of card clicks"`
	ClickRate         float64 `json:"click_rate" jsonschema:"Card click-through rate"`
	TeaserImpressions float64 `json:"teaser_impressions" jsonschema:"Number of card teaser impressions"`
	TeaserClicks      float64 `json:"teaser_clicks" jsonschema:"Number of card teaser clicks"`
	TeaserClickRate   float64 `json:"teaser_click_rate" jsonschema:"Card teaser click-through rate"`
}

type ImpressionStats struct {
	Impressions  float64 `json:"impressions" jsonschema:"Number of video thumbnail impressions in the date range from the YouTube Reporting API reach report"`
	CTR          float64 `json:"click_through_rate" jsonschema:"Thumbnail impression click-through rate as a fraction from 0 to 1, weighted by impressions"`
	CTRPercent   float64 `json:"click_through_rate_percent" jsonschema:"Thumbnail impression click-through rate as a percentage from 0 to 100"`
	DaysWithData int     `json:"days_with_data" jsonschema:"Number of days in the range with reach data"`
	FirstDate    string  `json:"first_date,omitempty" jsonschema:"First date with reach data in the range"`
	LastDate     string  `json:"last_date,omitempty" jsonschema:"Last date with reach data in the range"`
	Status       string  `json:"status" jsonschema:"Reach data status: pending, ok, partial, or unavailable"`
	Message      string  `json:"message,omitempty" jsonschema:"Additional details about reach data availability"`
}

type PlaylistStats struct {
	Added   float64 `json:"added_to_playlists" jsonschema:"Number of times the video was added to playlists"`
	Removed float64 `json:"removed_from_playlists" jsonschema:"Number of times the video was removed from playlists"`
}

type RowData struct {
	Label   string             `json:"label" jsonschema:"The dimension value for this row (date, country, traffic source, elapsed video ratio, etc.)"`
	Metrics map[string]float64 `json:"metrics" jsonschema:"Metric values keyed by the YouTube Analytics metric name (views, estimatedMinutesWatched, likes, shares, audienceWatchRatio, etc.)"`
}

type AnalyticsResponse struct {
	VideoID           string          `json:"video_id" jsonschema:"The ID of the video"`
	DateRange         DateRange       `json:"date_range" jsonschema:"Base stats such as views, watch time, AVD and AVP"`
	Overview          OverviewStats   `json:"overview" jsonschema:"Base stats such as views, watch time, AVD and AVP"`
	Engagement        EngagementStats `json:"engagement" jsonschema:"Engagement stats for the video"`
	Impressions       ImpressionStats `json:"impressions" jsonschema:"Thumbnail impressions and click-through rate from the YouTube Reporting API"`
	Cards             CardStats       `json:"cards" jsonschema:"Card and card teaser performance"`
	Playlists         PlaylistStats   `json:"playlists" jsonschema:"Playlist add/remove stats"`
	SubscriberGrowth  []RowData       `json:"subscriber_growth" jsonschema:"Daily subscriber gained/lost for this video"`
	TrafficSources    []RowData       `json:"traffic_sources" jsonschema:"Where users are seeing the video"`
	PlaybackLocations []RowData       `json:"playback_locations" jsonschema:"Where playback occurred (WATCH, SHORTS_FEED, BROWSE, SEARCH, etc.)"`
	SubscribedStatus  []RowData       `json:"subscribed_status" jsonschema:"Views split by SUBSCRIBED vs UNSUBSCRIBED viewers"`
	ContentTypes      []RowData       `json:"content_types" jsonschema:"Views split by creator content type (SHORTS, VIDEO_ON_DEMAND, LIVE_STREAM)"`
	Retention         []RowData       `json:"retention" jsonschema:"The retention graph"`
	DropPoints        []RowData       `json:"drop_points" jsonschema:"Audience drop points by elapsed video time ratio"`
	Geography         []RowData       `json:"geography" jsonschema:"Where users are watching the videos"`
	DeviceTypes       []RowData       `json:"device_types" jsonschema:"The devices users are watching the video on"`
	AgeGroups         []RowData       `json:"age_groups" jsonschema:"The age range of viewers"`
	Gender            []RowData       `json:"gender" jsonschema:"The gender of viewers"`
	DailyBreakdown    []RowData       `json:"daily_breakdown" jsonschema:"Daily stats"`
	Type              VideoType       `json:"content_type" jsonschema:"weather the content is longform or shortform"`
}

type ChannelStats struct {
	ID              string `json:"id" jsonschema:"Channel ID"`
	Title           string `json:"title" jsonschema:"Title or name of the channel"`
	Description     string `json:"description" jsonschema:"Channel Description"`
	CustomURL       string `json:"custom_url" jsonschema:"Channel URL - typically the Handle"`
	PublishedAt     string `json:"published_at" jsonschema:"When the channel was publisehd or created"`
	Thumbnail       string `json:"thumbnail" jsonschema:"The channel icon url"`
	Banner          string `json:"banner" jsonschema:"The channel banner url"`
	SubscriberCount uint64 `json:"subscriber_count" jsonschema:"The number of subscribers"`
	VideoCount      uint64 `json:"video_count" jsonschema:"The number of videos"`
	TotalViewCount  uint64 `json:"total_view_count" jsonschema:"The total views"`
	Country         string `json:"country" jsonschema:"The country"`
	Keywords        string `json:"keywords" jsonschema:"Keywords or tags of the channel"`
}

type ChannelAnalyticsResponse struct {
	DateRange         DateRange       `json:"date_range" jsonschema:"Date range for the channel data"`
	Overview          OverviewStats   `json:"overview" jsonschema:"Base stats such as views, watch time, AVD and AVP"`
	Engagement        EngagementStats `json:"engagement" jsonschema:"Channel engagement stats"`
	Impressions       ImpressionStats `json:"impressions" jsonschema:"Channel thumbnail impressions and click-through rate from the YouTube Reporting API"`
	Cards             CardStats       `json:"cards" jsonschema:"Card and card teaser performance"`
	Playlists         PlaylistStats   `json:"playlists" jsonschema:"Playlist add/remove stats"`
	SubscriberGrowth  []RowData       `json:"subscriber_growth" jsonschema:"Graph of Subscriber growth"`
	TopVideosLong     []VideoDetail   `json:"top_longform" jsonschema:"Top 10 longform videos"`
	TopVideosShort    []VideoDetail   `json:"top_shortform" jsonschema:"Top 10 shortform videos"`
	TrafficSources    []RowData       `json:"traffic_sources" jsonschema:"Where users are seeing the video from"`
	PlaybackLocations []RowData       `json:"playback_locations" jsonschema:"Where playback occurred (WATCH, SHORTS_FEED, BROWSE, SEARCH, etc.)"`
	SubscribedStatus  []RowData       `json:"subscribed_status" jsonschema:"Views split by SUBSCRIBED vs UNSUBSCRIBED viewers"`
	ContentTypes      []RowData       `json:"content_types" jsonschema:"Views split by creator content type (SHORTS, VIDEO_ON_DEMAND, LIVE_STREAM)"`
	Geography         []RowData       `json:"geography" jsonschema:"Locations of those who watch the video"`
	DeviceTypes       []RowData       `json:"device_types" jsonschema:"What devices users use"`
	AgeGroups         []RowData       `json:"age_groups" jsonschema:"The age range of users"`
	Gender            []RowData       `json:"gender" jsonschema:"The gender of users"`
	DailyBreakdown    []RowData       `json:"daily_breakdown" jsonschema:"Breakdown of views, subs gained, likes, shares per day"`
}

type Comment struct {
	ID          string `json:"id" jsonschema:"The ID of the comment"`
	Author      string `json:"author" jsonschema:"The author of the comment"`
	Text        string `json:"text" jsonschema:"The text of the comment"`
	LikeCount   int64  `json:"like_count" jsonschema:"The number of likes of the comment"`
	PublishedAt string `json:"published_at" jsonschema:"When the comment was published"`
	UpdatedAt   string `json:"updated_at" jsonschema:"When the comment was updated"`
}

type CommentsResponse struct {
	VideoID  string    `json:"video_id" jsonschema:"The associated video"`
	Total    int       `json:"total" jsonschema:"The total number of comments retrieved"`
	Limit    int       `json:"limit" jsonschema:"The given limit"`
	Comments []Comment `json:"comments" jsonschema:"The comments in the video"`
}

type reachRow struct {
	Date        string  `json:"date"`
	ChannelID   string  `json:"channel_id,omitempty"`
	VideoID     string  `json:"video_id"`
	Impressions float64 `json:"impressions"`
	CTR         float64 `json:"ctr"`
}

type cachedReachReport struct {
	ID         string     `json:"id"`
	JobID      string     `json:"job_id"`
	CreateTime string     `json:"create_time,omitempty"`
	StartTime  string     `json:"start_time,omitempty"`
	EndTime    string     `json:"end_time,omitempty"`
	Rows       []reachRow `json:"rows"`
}

type reachCache struct {
	Version int                          `json:"version"`
	Reports map[string]cachedReachReport `json:"reports"`
}

type reachRefreshState struct {
	LastChecked time.Time `json:"last_checked"`
	LastSuccess time.Time `json:"last_success"`
	NextCheck   time.Time `json:"next_check"`
	HasReports  bool      `json:"has_reports"`
	LastError   string    `json:"last_error,omitempty"`
}

type ReportingStatus struct {
	Status      string `json:"status" jsonschema:"Reach report status: not_checked, pending, ready, or error"`
	HasReports  bool   `json:"has_reports" jsonschema:"Whether reach reports have been downloaded"`
	LastChecked string `json:"last_checked,omitempty" jsonschema:"Last Reporting API check in RFC3339 format"`
	LastSuccess string `json:"last_success,omitempty" jsonschema:"Last successful Reporting API check in RFC3339 format"`
	NextCheck   string `json:"next_check,omitempty" jsonschema:"Next scheduled Reporting API check in RFC3339 format"`
	LastError   string `json:"last_error,omitempty" jsonschema:"Last Reporting API refresh error, if any"`
}
