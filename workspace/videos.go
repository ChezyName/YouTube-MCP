package workspace

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

func videoAsJSON(videoName string) string {
	var b strings.Builder

	for _, r := range strings.ToLower(videoName) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
			b.WriteRune(r)
		case unicode.IsSpace(r):
			b.WriteRune('_')
		}
	}

	return b.String() + ".json"
}

func GetVideoPlan(year string, videoName string) (VideoPlan, error) {
	dir, err := GetVideosDir(year)
	if err != nil {
		return VideoPlan{}, err
	}

	videoFile := filepath.Join(dir, videoAsJSON(videoName))
	if _, err := os.Stat(videoFile); os.IsNotExist(err) {
		return VideoPlan{}, fmt.Errorf("ERROR: video plan does not exist or other error: %v", err)
	}

	file, err := os.ReadFile(videoFile)
	if err != nil {
		return VideoPlan{}, fmt.Errorf("error reading video plan %s/%s: %w", year, videoFile, err)
	}

	var videoPlan VideoPlan
	if err := json.Unmarshal(file, &videoPlan); err != nil {
		return VideoPlan{}, fmt.Errorf("invalid JSON in video plan %s/%s: %w", year, videoFile, err)
	}

	if videoPlan.Notes == nil {
		videoPlan.Notes = []string{}
	}

	return videoPlan, nil
}

func SetVideoPlan(year string, videoName string, plan VideoPlan) error {
	dir, err := GetVideosDir(year)
	if err != nil {
		return err
	}

	videoFile := filepath.Join(dir, videoAsJSON(videoName))

	bytes, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return fmt.Errorf("error encoding video plan for %s/%s: %w", year, videoName, err)
	}

	if err := os.WriteFile(videoFile, bytes, 0644); err != nil {
		return fmt.Errorf("error saving video plan for %s/%s: %w", year, videoName, err)
	}

	return nil
}

func GetVideoPlansByYear(year string) (VideoPlansByYear, error) {
	dir, err := GetVideosDir(year)
	if err != nil {
		return VideoPlansByYear{}, err
	}

	yearNum, err := strconv.Atoi(year)
	if err != nil {
		return VideoPlansByYear{}, fmt.Errorf("invalid year %q: %w", year, err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return VideoPlansByYear{}, fmt.Errorf("error reading video plans for %s: %w", year, err)
	}

	plans := VideoPlansByYear{Year: yearNum, Videos: []string{}}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		plans.Videos = append(plans.Videos, strings.TrimSuffix(entry.Name(), ".json"))
	}
	plans.Count = len(plans.Videos)

	return plans, nil
}
