package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/ChezyName/YouTube-MCP/config"
)

func IsWorkspaceEnabled() bool {
	cfg := config.GetConfig()
	if cfg == nil {
		return false
	}

	return cfg.Workspace
}

func getWorkspaceDir() (string, error) {
	dir, err := config.GetConfigDir()
	if err != nil {
		return "", err
	}

	workspaceDir := filepath.Join(dir, "/workspace")
	if _, err := os.Stat(workspaceDir); os.IsNotExist(err) {
		os.MkdirAll(workspaceDir, 0755)
	}

	return workspaceDir, nil
}

var yearRegex = regexp.MustCompile(`^(19|20)\d{2}$`) // any 4 digit year between 1900 to 2099

func GetYearDir(year string) (string, error) {
	dir, err := getWorkspaceDir()
	if err != nil {
		return "", err
	}

	if !yearRegex.MatchString(year) {
		return "", fmt.Errorf("invalid year %q: must be 1900-2099", year)
	}

	yearDir := filepath.Join(dir, year)
	if _, err := os.Stat(yearDir); os.IsNotExist(err) {
		os.MkdirAll(yearDir, 0755)
	}

	return yearDir, nil
}

func GetVideosDir(year string) (string, error) {
	dir, err := GetYearDir(year)
	if err != nil {
		return "", err
	}

	videosDir := filepath.Join(dir, "/videos")
	if _, err := os.Stat(videosDir); os.IsNotExist(err) {
		os.MkdirAll(videosDir, 0755)
	}

	return videosDir, nil
}
