package youtube

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ChezyName/YouTube-MCP/config"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
	youtubeAnalytics "google.golang.org/api/youtubeanalytics/v2"
)

func fetchMetrics(svc *youtubeAnalytics.Service, videoID, startDate, endDate, metrics, dimensions string) (*youtubeAnalytics.QueryResponse, error) {
	call := svc.Reports.Query().
		Ids("channel==MINE").
		StartDate(startDate).
		EndDate(endDate).
		Metrics(metrics).
		Filters("video==" + videoID)

	if dimensions != "" {
		call = call.Dimensions(dimensions)
	}

	return call.Do()
}

// turns graph data into labeled rows.
// Column 0 is the dimension (the row label) and every remaining column is kept
// as a named metric using the API's column headers, so no values are dropped.
func toRows(res *youtubeAnalytics.QueryResponse) []RowData {
	if res == nil {
		return nil
	}
	var rows []RowData
	for _, row := range res.Rows {
		r := RowData{Metrics: map[string]float64{}}
		for i, cell := range row {
			name := ""
			if i < len(res.ColumnHeaders) && res.ColumnHeaders[i] != nil {
				name = res.ColumnHeaders[i].Name
			}

			switch v := cell.(type) {
			case string:
				if i == 0 {
					r.Label = v
				}
			case float64:
				if i == 0 {
					// Numeric dimensions such as elapsedVideoTimeRatio.
					r.Label = strconv.FormatFloat(v, 'f', -1, 64)
					continue
				}
				if name == "" {
					name = fmt.Sprintf("value%d", i)
				}
				r.Metrics[name] = v
			}
		}
		rows = append(rows, r)
	}
	return rows
}

/*
(defaults to 90days)
Params:

	start: start date for range, needs end date (defaults to -90days)
	end: end date for range
	range: custom numbers, in days or Lifetime - this superseeds all
*/
//TODO: use waitgroup to load all data async (all at once in threads)
func GetAnalyticsForVideo(videoID string, startDate string, endDate string) (AnalyticsResponse, error) {
	client, err := config.GetOAuthClient()
	if err != nil {
		return AnalyticsResponse{}, err
	}

	svc, err := youtubeAnalytics.NewService(context.Background(), option.WithHTTPClient(client))
	if err != nil {
		return AnalyticsResponse{}, err
	}

	analytics := AnalyticsResponse{
		VideoID:   videoID,
		DateRange: DateRange{Start: startDate, End: endDate},
	}

	var analyticsWaitgroup sync.WaitGroup
	var analyticsMutex sync.Mutex

	runTask := func(task func()) {
		analyticsWaitgroup.Add(1)
		go func() {
			defer analyticsWaitgroup.Done()
			task()
		}()
	}

	// Metrics for the main stats — views, engaged views, watch time, AVD, AVP, Premium
	runTask(func() {
		if res, err := fetchMetrics(svc, videoID, startDate, endDate,
			"views,engagedViews,estimatedMinutesWatched,averageViewDuration,averageViewPercentage,redViews,estimatedRedMinutesWatched", ""); err == nil && len(res.Rows) > 0 {
			row := res.Rows[0]
			analyticsMutex.Lock()
			analytics.Overview = OverviewStats{
				Views:             row[0].(float64),
				EngagedViews:      row[1].(float64),
				WatchTimeHours:    row[2].(float64) / 60,
				AVD:               row[3].(float64),
				AVP:               row[4].(float64),
				PremiumViews:      row[5].(float64),
				PremiumWatchHours: row[6].(float64) / 60,
			}
			analyticsMutex.Unlock()
		}
	})

	// Metrics for other stats. The private Analytics API returns real dislike
	// counts for the channel owner, unlike the public Data API.
	runTask(func() {
		if res, err := fetchMetrics(svc, videoID, startDate, endDate,
			"likes,dislikes,comments,shares,subscribersGained,subscribersLost", ""); err == nil && len(res.Rows) > 0 {
			row := res.Rows[0]
			analyticsMutex.Lock()
			analytics.Engagement = EngagementStats{
				Likes:           row[0].(float64),
				Dislikes:        row[1].(float64),
				Comments:        row[2].(float64),
				Shares:          row[3].(float64),
				Subscribers:     row[4].(float64),
				SubscribersLost: row[5].(float64),
			}
			analyticsMutex.Unlock()
		}
	})

	// Thumbnail impressions and CTR via the Reporting API reach report
	runTask(func() {
		stats := getThumbnailReach(videoID, startDate, endDate)
		analyticsMutex.Lock()
		analytics.Impressions = stats
		analyticsMutex.Unlock()
	})

	// Cards and card teasers
	runTask(func() {
		if res, err := fetchMetrics(svc, videoID, startDate, endDate,
			"cardImpressions,cardClicks,cardClickRate,cardTeaserImpressions,cardTeaserClicks,cardTeaserClickRate", ""); err == nil && len(res.Rows) > 0 {
			row := res.Rows[0]
			analyticsMutex.Lock()
			analytics.Cards = CardStats{
				Impressions:       row[0].(float64),
				Clicks:            row[1].(float64),
				ClickRate:         row[2].(float64),
				TeaserImpressions: row[3].(float64),
				TeaserClicks:      row[4].(float64),
				TeaserClickRate:   row[5].(float64),
			}
			analyticsMutex.Unlock()
		}
	})

	// Playlist adds / removes
	runTask(func() {
		if res, err := fetchMetrics(svc, videoID, startDate, endDate,
			"videosAddedToPlaylists,videosRemovedFromPlaylists", ""); err == nil && len(res.Rows) > 0 {
			row := res.Rows[0]
			analyticsMutex.Lock()
			analytics.Playlists = PlaylistStats{
				Added:   row[0].(float64),
				Removed: row[1].(float64),
			}
			analyticsMutex.Unlock()
		}
	})

	// Subscriber growth over time
	runTask(func() {
		if res, err := fetchMetrics(svc, videoID, startDate, endDate,
			"subscribersGained,subscribersLost", "day"); err == nil {
			analyticsMutex.Lock()
			analytics.SubscriberGrowth = toRows(res)
			analyticsMutex.Unlock()
		}
	})

	// Playback locations
	runTask(func() {
		if res, err := fetchMetrics(svc, videoID, startDate, endDate,
			"views,estimatedMinutesWatched", "insightPlaybackLocationType"); err == nil {
			analyticsMutex.Lock()
			analytics.PlaybackLocations = toRows(res)
			analyticsMutex.Unlock()
		}
	})

	// Subscribed vs unsubscribed viewers
	runTask(func() {
		if res, err := fetchMetrics(svc, videoID, startDate, endDate,
			"views,estimatedMinutesWatched", "subscribedStatus"); err == nil {
			analyticsMutex.Lock()
			analytics.SubscribedStatus = toRows(res)
			analyticsMutex.Unlock()
		}
	})

	// Creator content type (Shorts / longform / live)
	runTask(func() {
		if res, err := fetchMetrics(svc, videoID, startDate, endDate,
			"views,estimatedMinutesWatched", "creatorContentType"); err == nil {
			analyticsMutex.Lock()
			analytics.ContentTypes = toRows(res)
			analyticsMutex.Unlock()
		}
	})

	// Age groups
	runTask(func() {
		if res, err := fetchMetrics(svc, videoID, startDate, endDate,
			"viewerPercentage", "ageGroup"); err == nil {
			analyticsMutex.Lock()
			analytics.AgeGroups = toRows(res)
			analyticsMutex.Unlock()
		}
	})

	// Gender
	runTask(func() {
		if res, err := fetchMetrics(svc, videoID, startDate, endDate,
			"viewerPercentage", "gender"); err == nil {
			analyticsMutex.Lock()
			analytics.Gender = toRows(res)
			analyticsMutex.Unlock()
		}
	})

	// Traffic sources
	runTask(func() {
		if res, err := fetchMetrics(svc, videoID, startDate, endDate,
			"views,estimatedMinutesWatched", "insightTrafficSourceType"); err == nil {
			analyticsMutex.Lock()
			analytics.TrafficSources = toRows(res)
			analyticsMutex.Unlock()
		}
	})

	// Retention graph (full curve)
	runTask(func() {
		if res, err := fetchMetrics(svc, videoID, startDate, endDate,
			"audienceWatchRatio,relativeRetentionPerformance", "elapsedVideoTimeRatio"); err == nil {
			analyticsMutex.Lock()
			analytics.Retention = toRows(res)
			analyticsMutex.Unlock()
		}
	})

	// Drop points (started / stopped watching per segment)
	runTask(func() {
		if res, err := fetchMetrics(svc, videoID, startDate, endDate,
			"startedWatching,stoppedWatching,totalSegmentImpressions", "elapsedVideoTimeRatio"); err == nil {
			analyticsMutex.Lock()
			analytics.DropPoints = toRows(res)
			analyticsMutex.Unlock()
		}
	})

	// Geography
	runTask(func() {
		if res, err := fetchMetrics(svc, videoID, startDate, endDate,
			"views,estimatedMinutesWatched", "country"); err == nil {
			analyticsMutex.Lock()
			analytics.Geography = toRows(res)
			analyticsMutex.Unlock()
		}
	})

	// Device types
	runTask(func() {
		if res, err := fetchMetrics(svc, videoID, startDate, endDate,
			"views,estimatedMinutesWatched", "deviceType"); err == nil {
			analyticsMutex.Lock()
			analytics.DeviceTypes = toRows(res)
			analyticsMutex.Unlock()
		}
	})

	// Daily breakdown
	runTask(func() {
		if res, err := fetchMetrics(svc, videoID, startDate, endDate,
			"views,estimatedMinutesWatched,likes,shares", "day"); err == nil {
			analyticsMutex.Lock()
			analytics.DailyBreakdown = toRows(res)
			analyticsMutex.Unlock()
		}
	})

	analyticsWaitgroup.Wait()

	videoType := Longform
	if isShort(videoID) {
		videoType = Short
	}
	analytics.Type = videoType

	return analytics, nil
}

func GetTopVideoIDs(startDate string, endDate string, Limit int64, vType *VideoType, channelHandle string) ([]string, error) {
	client, err := config.GetOAuthClient()
	if err != nil {
		return nil, err
	}

	var Handle = config.GetConfig().ChannelHandle
	if channelHandle != "" {
		Handle = channelHandle
	}

	if !strings.Contains(Handle, "@") {
		return nil, fmt.Errorf("'%s' is not a valid Channel Handle, channel handles must include '@'", channelHandle)
	}

	ctx := context.Background()
	//do not use analytics, shows private or unlisted videos
	dataSvc, dataErr := youtube.NewService(ctx, option.WithHTTPClient(client))

	if dataErr != nil {
		return nil, dataErr
	}

	tAfter, errAfter := time.Parse("2006-01-02", startDate)
	tBefore, errBefore := time.Parse("2006-01-02", endDate)

	if errAfter != nil || errBefore != nil {
		return nil, fmt.Errorf("invalid date format: use YYYY-MM-DD")
	}

	tAfter = time.Date(tAfter.Year(), tAfter.Month(), tAfter.Day(), 0, 0, 0, 0, time.UTC)
	tBefore = time.Date(tBefore.Year(), tBefore.Month(), tBefore.Day(), 23, 59, 59, 0, time.UTC)

	chanCall, err := dataSvc.Channels.List([]string{"id"}).ForHandle(Handle).Do()

	if err != nil || len(chanCall.Items) == 0 {
		return nil, fmt.Errorf("failed to resolve handle to ID: %v", err)
	}

	// Need this to get Top Videos for X
	actualChannelID := chanCall.Items[0].Id

	// Get the Top Videos (any type) - with no limit, filters below
	call := dataSvc.Search.List([]string{"snippet"}).
		ChannelId(actualChannelID).                   // Only your videos
		Type("video").                                // No playlists or channels
		Order("viewCount").                           // Sort by total views (lifetime)
		MaxResults(Limit).                            // Respect your limit
		PublishedAfter(tAfter.Format(time.RFC3339)).  // Google expoects the RFC3330 format
		PublishedBefore(tBefore.Format(time.RFC3339)) // Same here

	res, err := call.Do()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[TOP VIDEOS ERROR]: %v\n", err)
		return nil, err
	}

	if len(res.Items) == 0 {
		return []string{}, nil
	}

	var rawIDs []string
	for _, item := range res.Items {
		if item.Id.VideoId != "" {
			rawIDs = append(rawIDs, item.Id.VideoId)
		}
	}

	startPtr, _ := time.Parse("2006-01-02", startDate)
	endPtr, _ := time.Parse("2006-01-02", endDate)

	var filteredIDs []string
	type result struct {
		vType   VideoType
		videoID string
	}
	resultsChan := make(chan result)
	var wg sync.WaitGroup

	//Use Data API to make sure each video is part of the top X [50 videos at a time]
	for i := 0; i < len(rawIDs); i += 50 {
		endIdx := i + 50
		if endIdx > len(rawIDs) {
			endIdx = len(rawIDs)
		}

		chunk := rawIDs[i:endIdx]
		videoDataRes, err := dataSvc.Videos.List([]string{"snippet"}).
			Id(strings.Join(chunk, ",")).
			Do()
		if err != nil {
			return nil, fmt.Errorf("Data API Error: %v", err)
		}

		for _, item := range videoDataRes.Items {
			pubTime, err := time.Parse(time.RFC3339, item.Snippet.PublishedAt)
			if err != nil {
				continue
			}

			// 3. Filter: Only include if the video was PUBLISHED within the range
			if (pubTime.After(startPtr) || pubTime.Equal(startPtr)) &&
				(pubTime.Before(endPtr) || pubTime.Equal(endPtr)) {
				//allow it here,
				wg.Add(1)
				go func(vidID string) {
					defer wg.Done()

					videoType := Longform
					if isShort(vidID) {
						videoType = Short
					}

					resultsChan <- result{videoID: vidID, vType: videoType}
				}(item.Id)
			}
		}
	}

	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	for res := range resultsChan {
		if vType.GetType() == Both || res.vType.GetType() == vType.GetType() {
			filteredIDs = append(filteredIDs, res.videoID)
		}
	}

	return filteredIDs, nil
}
