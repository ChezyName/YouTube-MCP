// Using the YouTube Reporting API to recieve data, typically 24-48 hrs behind
package youtube

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ChezyName/YouTube-MCP/config"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
	youtubereporting "google.golang.org/api/youtubereporting/v1"
)

const (
	reachReportTypeID        = "channel_reach_basic_a1"
	reachJobName             = "YouTube-MCP reach basic"
	reachFileName            = "youtube_reach_reports.json"
	reachTimeFileName        = "youtube_reach_report_time.json"
	reachCacheVersion        = 1
	reachJobPendingCheckTime = "15m" // when the data does NOT exist and to check YouTube Reporting API
	reachJobRefreshTime      = "12h" // when the data does exist and to refresh from the YouTube Reporting API (re-download)
	reachJobErrorCheckTime   = "1h"  // when the data exists and a refresh fails
	reachPendingMessage      = "No thumbnail reach reports are available yet. YouTube generates these reports daily; the first report can take 24-48 hours to appear."
	reachNewJobMessage       = "Created a YouTube Reporting API job for thumbnail reach data. YouTube generates these reports daily; the first report can take 24-48 hours to appear."
)

var reachCacheMu sync.Mutex

func getReachFile() (string, error) {
	dir, err := config.GetTempDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, reachFileName), nil
}

func getReachTimeFile() (string, error) {
	dir, err := config.GetTempDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, reachTimeFileName), nil
}

func GetReportingStatus() ReportingStatus {
	state, err := loadReachRefreshState()
	if err != nil {
		return ReportingStatus{
			Status:    "error",
			LastError: "Could not read the reach refresh schedule: " + shortReachError(err),
		}
	}

	status := ReportingStatus{
		Status:      "not_checked",
		HasReports:  state.HasReports,
		LastChecked: formatReachTime(state.LastChecked),
		LastSuccess: formatReachTime(state.LastSuccess),
		NextCheck:   formatReachTime(state.NextCheck),
		LastError:   state.LastError,
	}
	if state.LastError != "" {
		status.Status = "error"
	} else if state.HasReports {
		status.Status = "ready"
	} else if !state.LastChecked.IsZero() {
		status.Status = "pending"
	}
	return status
}

func formatReachTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

func ReportingCheck() bool {
	if config.GetConfig() == nil {
		return false
	}

	client, err := config.GetOAuthClient()
	if err != nil {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	svc, err := youtubereporting.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return false
	}

	_, err = svc.ReportTypes.List().Do()
	return err == nil
}

func RefreshReachCache(ctx context.Context) error {
	reachCacheMu.Lock()
	defer reachCacheMu.Unlock()

	_, _, warnings, err, _ := refreshReachCacheRecorded(ctx)
	if err != nil {
		return err
	}
	if len(warnings) > 0 {
		return errors.New(strings.Join(warnings, " "))
	}
	return nil
}

func getThumbnailReach(videoID, startDate, endDate string) ImpressionStats {
	reachCacheMu.Lock()
	defer reachCacheMu.Unlock()
	return fetchThumbnailReach(context.Background(), videoID, startDate, endDate)
}

func fetchThumbnailReach(ctx context.Context, videoID, startDate, endDate string) ImpressionStats {
	if cache, warnings, ready := reachCacheReady(); ready {
		return buildReachStats(cache, warnings, false, videoID, startDate, endDate)
	}

	cache, createdJob, warnings, err, _ := refreshReachCacheRecorded(ctx)
	if err != nil {
		stats := aggregateReach(cache.Reports, startDate, endDate, videoID)
		if stats.DaysWithData > 0 {
			stats.Status = "partial"
			stats.Message = "Showing cached thumbnail reach data; refreshing failed: " + reachErrorMessage(err)
		} else {
			stats.Status = "unavailable"
			stats.Message = reachErrorMessage(err)
		}
		if len(warnings) > 0 {
			stats.Message += " " + strings.Join(warnings, " ")
		}
		return stats
	}

	return buildReachStats(cache, warnings, createdJob, videoID, startDate, endDate)
}

func buildReachStats(cache reachCache, warnings []string, createdJob bool, videoID, startDate, endDate string) ImpressionStats {
	stats := aggregateReach(cache.Reports, startDate, endDate, videoID)
	if createdJob && stats.DaysWithData == 0 {
		stats.Status = "pending"
		stats.Message = reachNewJobMessage
		if len(warnings) > 0 {
			stats.Message += " " + strings.Join(warnings, " ")
		}
		return stats
	}

	if stats.DaysWithData > 0 {
		if len(warnings) > 0 {
			stats.Status = "partial"
			stats.Message = strings.Join(warnings, " ")
		} else {
			stats.Status = "ok"
		}
		return stats
	}

	if len(warnings) > 0 {
		stats.Status = "partial"
		stats.Message = strings.Join(warnings, " ")
		return stats
	}

	if len(cache.Reports) == 0 {
		stats.Status = "pending"
		stats.Message = reachPendingMessage
		return stats
	}

	stats.Status = "ok"
	stats.Message = "No thumbnail reach data matched this range. Recent dates may not be reported yet, or the selected content had no thumbnail impressions."
	return stats
}

func reachCacheReady() (reachCache, []string, bool) {
	cache, cacheErr := loadReachCache()
	if cacheErr != nil {
		return cache, nil, false
	}

	state, stateErr := loadReachRefreshState()
	if stateErr != nil || state.NextCheck.IsZero() || !time.Now().Before(state.NextCheck) {
		return cache, nil, false
	}
	if state.HasReports && len(cache.Reports) == 0 {
		return cache, nil, false
	}

	warnings := []string{}
	if state.LastError != "" {
		warnings = append(warnings, "The last YouTube reach refresh failed: "+state.LastError)
	}
	return cache, warnings, true
}

func reachNextDelay(hasReports, failed bool) time.Duration {
	raw := reachJobPendingCheckTime
	if hasReports {
		if failed {
			raw = reachJobErrorCheckTime
		} else {
			raw = reachJobRefreshTime
		}
	}

	delay, err := time.ParseDuration(raw)
	if err != nil || delay <= 0 {
		return 15 * time.Minute
	}
	return delay
}

func reachScheduleDelay() time.Duration {
	state, err := loadReachRefreshState()
	if err != nil || state.NextCheck.IsZero() {
		return 0
	}
	delay := time.Until(state.NextCheck)
	if delay < 0 {
		return 0
	}
	return delay
}

func refreshReachCacheRecorded(ctx context.Context) (reachCache, bool, []string, error, time.Duration) {
	cache, createdJob, warnings, err := refreshReachCache(ctx)
	hasReports := len(cache.Reports) > 0
	failed := err != nil || len(warnings) > 0
	delay, stateErr := recordReachRefresh(time.Now(), hasReports, failed, warnings, err)
	if stateErr != nil {
		warnings = append(warnings, "Could not save the reach refresh schedule: "+shortReachError(stateErr))
		delay = reachNextDelay(hasReports, true)
	}
	return cache, createdJob, warnings, err, delay
}

func recordReachRefresh(now time.Time, hasReports, failed bool, warnings []string, refreshErr error) (time.Duration, error) {
	state, _ := loadReachRefreshState()
	state.LastChecked = now
	if failed {
		if refreshErr != nil {
			state.LastError = shortReachError(refreshErr)
		} else {
			state.LastError = strings.Join(warnings, " ")
		}
	} else {
		state.LastSuccess = now
		state.LastError = ""
	}
	state.HasReports = hasReports
	delay := reachNextDelay(hasReports, failed)
	state.NextCheck = now.Add(delay)

	if err := saveReachRefreshState(state); err != nil {
		return delay, err
	}
	return delay, nil
}

func reachRefreshOnSchedule(ctx context.Context) time.Duration {
	reachCacheMu.Lock()
	defer reachCacheMu.Unlock()

	if _, _, ready := reachCacheReady(); ready {
		return reachScheduleDelay()
	}

	_, _, warnings, err, delay := refreshReachCacheRecorded(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[REACH ERROR] %v\n", err)
	} else if len(warnings) > 0 {
		fmt.Fprintf(os.Stderr, "[REACH WARNING] %s\n", strings.Join(warnings, " "))
	}
	if delay <= 0 {
		return reachNextDelay(false, true)
	}
	return delay
}

func RunReachScheduler(ctx context.Context) {
	for {
		timer := time.NewTimer(reachRefreshOnSchedule(ctx))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func refreshReachCache(ctx context.Context) (reachCache, bool, []string, error) {
	cache, cacheErr := loadReachCache()
	warnings := []string{}
	if cacheErr != nil {
		cache = newReachCache()
		warnings = append(warnings, "Could not read the reach cache: "+shortReachError(cacheErr))
	}

	client, err := config.GetOAuthClient()
	if err != nil {
		return cache, false, warnings, err
	}

	svc, err := youtubereporting.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return cache, false, warnings, err
	}

	jobs, err := listReachJobs(svc)
	if err != nil {
		return cache, false, warnings, err
	}

	createdJob := false
	hasActiveJob := false
	for _, job := range jobs {
		if reachJobIsActive(job) {
			hasActiveJob = true
			break
		}
	}
	if !hasActiveJob {
		_, err := svc.Jobs.Create(&youtubereporting.Job{
			Name:         reachJobName,
			ReportTypeId: reachReportTypeID,
		}).Do()
		if err != nil {
			return cache, false, warnings, err
		}
		createdJob = true
	}

	downloaded := 0
	for _, job := range jobs {
		reports, err := listReachReports(svc, job.Id)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("Could not list reports for job %s: %s", job.Id, shortReachError(err)))
			continue
		}
		for _, report := range reports {
			if report == nil || report.Id == "" {
				continue
			}
			if _, ok := cache.Reports[report.Id]; ok {
				continue
			}
			if report.DownloadUrl == "" {
				warnings = append(warnings, fmt.Sprintf("Report %s has no download URL", report.Id))
				continue
			}

			rows, err := downloadReachReport(ctx, client, report.DownloadUrl)
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("Could not download report %s: %s", report.Id, shortReachError(err)))
				continue
			}
			cache.Reports[report.Id] = cachedReachReport{
				ID:         report.Id,
				JobID:      report.JobId,
				CreateTime: report.CreateTime,
				StartTime:  report.StartTime,
				EndTime:    report.EndTime,
				Rows:       rows,
			}
			downloaded++
		}
	}

	if downloaded > 0 {
		if err := saveReachCache(cache); err != nil {
			warnings = append(warnings, "Could not save the reach cache: "+shortReachError(err))
		}
	}

	return cache, createdJob, warnings, nil
}

func newReachCache() reachCache {
	return reachCache{
		Version: reachCacheVersion,
		Reports: map[string]cachedReachReport{},
	}
}

func loadReachCache() (reachCache, error) {
	cache := newReachCache()
	path, err := getReachFile()
	if err != nil {
		return cache, err
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return cache, nil
	}
	if err != nil {
		return cache, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return cache, nil
	}
	if err := json.Unmarshal(data, &cache); err != nil {
		return newReachCache(), err
	}
	if cache.Version != reachCacheVersion || cache.Reports == nil {
		return newReachCache(), nil
	}
	return cache, nil
}

func saveReachCache(cache reachCache) error {
	path, err := getReachFile()
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".reach-cache-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	encoder := json.NewEncoder(tmp)
	if err := encoder.Encode(cache); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

func loadReachRefreshState() (reachRefreshState, error) {
	state := reachRefreshState{}
	path, err := getReachTimeFile()
	if err != nil {
		return state, err
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return state, nil
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return reachRefreshState{}, err
	}
	return state, nil
}

func saveReachRefreshState(state reachRefreshState) error {
	path, err := getReachTimeFile()
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".reach-time-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	encoder := json.NewEncoder(tmp)
	if err := encoder.Encode(state); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

func reachJobIsActive(job *youtubereporting.Job) bool {
	if job == nil {
		return false
	}
	if strings.TrimSpace(job.ExpireTime) == "" {
		return true
	}
	expiresAt, err := time.Parse(time.RFC3339Nano, job.ExpireTime)
	if err != nil {
		return true
	}
	return expiresAt.After(time.Now())
}

func listReachJobs(svc *youtubereporting.Service) ([]*youtubereporting.Job, error) {
	var jobs []*youtubereporting.Job
	pageToken := ""
	for {
		call := svc.Jobs.List().IncludeSystemManaged(true).PageSize(50)
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}
		res, err := call.Do()
		if err != nil {
			return nil, err
		}
		for _, job := range res.Jobs {
			if job != nil && job.ReportTypeId == reachReportTypeID {
				jobs = append(jobs, job)
			}
		}
		pageToken = res.NextPageToken
		if pageToken == "" {
			break
		}
	}
	return jobs, nil
}

func listReachReports(svc *youtubereporting.Service, jobID string) ([]*youtubereporting.Report, error) {
	var reports []*youtubereporting.Report
	pageToken := ""
	for {
		call := svc.Jobs.Reports.List(jobID).PageSize(100)
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}
		res, err := call.Do()
		if err != nil {
			return nil, err
		}
		reports = append(reports, res.Reports...)
		pageToken = res.NextPageToken
		if pageToken == "" {
			break
		}
	}
	return reports, nil
}

func downloadReachReport(ctx context.Context, client *http.Client, downloadURL string) ([]reachRow, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return nil, err
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return nil, fmt.Errorf("download returned HTTP %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}
	return parseReachCSV(res.Body)
}

func parseReachCSV(input io.Reader) ([]reachRow, error) {
	reader := csv.NewReader(input)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if err == io.EOF {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(header) > 0 {
		header[0] = strings.TrimPrefix(header[0], "\ufeff")
	}

	dateIdx, channelIdx, videoIdx, impressionsIdx, ctrIdx, hasHeader := reachColumnIndexes(header)
	var rows []reachRow

	appendRecord := func(record []string) error {
		row, err := parseReachRecord(record, dateIdx, channelIdx, videoIdx, impressionsIdx, ctrIdx)
		if err != nil {
			return err
		}
		rows = append(rows, row)
		return nil
	}

	if !hasHeader {
		dateIdx, channelIdx, videoIdx, impressionsIdx, ctrIdx = 0, 1, 2, 3, 4
		if len(header) < 5 {
			return nil, fmt.Errorf("unexpected reach report columns: %v", header)
		}
		if err := appendRecord(header); err != nil {
			return nil, err
		}
	}

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(record) == 0 || (len(record) == 1 && strings.TrimSpace(record[0]) == "") {
			continue
		}
		if err := appendRecord(record); err != nil {
			return nil, err
		}
	}
	return rows, nil
}

func reachColumnIndexes(header []string) (dateIdx, channelIdx, videoIdx, impressionsIdx, ctrIdx int, ok bool) {
	indexes := map[string]int{}
	for i, column := range header {
		indexes[strings.ToLower(strings.TrimSpace(column))] = i
	}

	dateIdx, okDate := indexes["date"]
	videoIdx, okVideo := indexes["video_id"]
	impressionsIdx, okImpressions := indexes["video_thumbnail_impressions"]
	ctrIdx, okCTR := indexes["video_thumbnail_impressions_ctr"]
	if !okDate || !okVideo || !okImpressions || !okCTR {
		return 0, 0, 0, 0, 0, false
	}

	channelIdx = -1
	if idx, ok := indexes["channel_id"]; ok {
		channelIdx = idx
	}
	return dateIdx, channelIdx, videoIdx, impressionsIdx, ctrIdx, true
}

func parseReachRecord(record []string, dateIdx, channelIdx, videoIdx, impressionsIdx, ctrIdx int) (reachRow, error) {
	requiredIdx := []int{dateIdx, videoIdx, impressionsIdx, ctrIdx}
	for _, idx := range requiredIdx {
		if idx < 0 || idx >= len(record) {
			return reachRow{}, fmt.Errorf("reach report row has %d columns, missing column %d", len(record), idx)
		}
	}

	date, ok := canonicalReachDate(record[dateIdx])
	if !ok {
		return reachRow{}, fmt.Errorf("invalid reach report date %q", record[dateIdx])
	}

	impressions, err := parseReachNumber(record[impressionsIdx])
	if err != nil {
		return reachRow{}, fmt.Errorf("invalid thumbnail impressions %q: %w", record[impressionsIdx], err)
	}
	if impressions < 0 {
		return reachRow{}, fmt.Errorf("negative thumbnail impressions %q", record[impressionsIdx])
	}

	ctr, err := parseReachNumber(record[ctrIdx])
	if err != nil {
		return reachRow{}, fmt.Errorf("invalid thumbnail CTR %q: %w", record[ctrIdx], err)
	}
	if ctr < 0 {
		return reachRow{}, fmt.Errorf("negative thumbnail CTR %q", record[ctrIdx])
	}
	if ctr > 1 {
		ctr /= 100
	}

	channelID := ""
	if channelIdx >= 0 && channelIdx < len(record) {
		channelID = strings.TrimSpace(record[channelIdx])
	}

	return reachRow{
		Date:        date,
		ChannelID:   channelID,
		VideoID:     strings.TrimSpace(record[videoIdx]),
		Impressions: impressions,
		CTR:         ctr,
	}, nil
}

func parseReachNumber(raw string) (float64, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return 0, nil
	}
	number, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(number) || math.IsInf(number, 0) {
		return 0, fmt.Errorf("value is not finite")
	}
	return number, nil
}

func canonicalReachDate(raw string) (string, bool) {
	value := strings.TrimSpace(raw)
	for _, layout := range []string{"2006-01-02", "20060102", "2006/01/02"} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.Format("2006-01-02"), true
		}
	}
	return "", false
}

func aggregateReach(reports map[string]cachedReachReport, startDate, endDate, videoID string) ImpressionStats {
	stats := ImpressionStats{}
	start, okStart := canonicalReachDate(startDate)
	end, okEnd := canonicalReachDate(endDate)
	if !okStart || !okEnd || start > end {
		return stats
	}

	type selectedReport struct {
		id         string
		createTime string
		startTime  string
	}
	selectedByDate := map[string]selectedReport{}

	for id, report := range reports {
		dates := map[string]struct{}{}
		for _, row := range report.Rows {
			if row.Date < start || row.Date > end {
				continue
			}
			dates[row.Date] = struct{}{}
		}
		for date := range dates {
			current, ok := selectedByDate[date]
			if !ok || reachReportIsNewer(id, report.CreateTime, report.StartTime, current.id, current.createTime, current.startTime) {
				selectedByDate[date] = selectedReport{
					id:         id,
					createTime: report.CreateTime,
					startTime:  report.StartTime,
				}
			}
		}
	}

	var totalImpressions float64
	var weightedCTR float64
	datesWithData := map[string]struct{}{}

	for date, selected := range selectedByDate {
		report := reports[selected.id]
		for _, row := range report.Rows {
			if row.Date != date {
				continue
			}
			if videoID != "" && row.VideoID != videoID {
				continue
			}
			totalImpressions += row.Impressions
			weightedCTR += row.Impressions * row.CTR
			datesWithData[date] = struct{}{}
		}
	}

	stats.Impressions = totalImpressions
	if totalImpressions > 0 {
		stats.CTR = weightedCTR / totalImpressions
		stats.CTRPercent = stats.CTR * 100
	}
	stats.DaysWithData = len(datesWithData)
	for date := range datesWithData {
		if stats.FirstDate == "" || date < stats.FirstDate {
			stats.FirstDate = date
		}
		if stats.LastDate == "" || date > stats.LastDate {
			stats.LastDate = date
		}
	}
	return stats
}

func reachReportIsNewer(aID, aCreate, aStart, bID, bCreate, bStart string) bool {
	aTime := reachReportTime(aCreate, aStart)
	bTime := reachReportTime(bCreate, bStart)
	if !aTime.Equal(bTime) {
		return aTime.After(bTime)
	}
	return aID > bID
}

func reachReportTime(createTime, startTime string) time.Time {
	for _, raw := range []string{createTime, startTime} {
		if parsed, err := time.Parse(time.RFC3339Nano, raw); err == nil {
			return parsed
		}
	}
	return time.Time{}
}

func reachErrorMessage(err error) string {
	if isReportingAPIDisabled(err) {
		return "YouTube Reporting API is not enabled for this Google Cloud project."
	}
	return "Thumbnail reach data is unavailable: " + shortReachError(err)
}

func isReportingAPIDisabled(err error) bool {
	var apiErr *googleapi.Error
	if !errors.As(err, &apiErr) || apiErr.Code != http.StatusForbidden {
		return false
	}
	for _, item := range apiErr.Errors {
		if item.Reason == "accessNotConfigured" {
			return true
		}
	}
	message := strings.ToLower(apiErr.Message)
	return strings.Contains(message, "has not been used in project") ||
		strings.Contains(message, "is disabled") ||
		strings.Contains(message, "accessnotconfigured")
}

func shortReachError(err error) string {
	if err == nil {
		return ""
	}
	message := strings.Join(strings.Fields(err.Error()), " ")
	if len(message) > 240 {
		return message[:240] + "..."
	}
	return message
}
