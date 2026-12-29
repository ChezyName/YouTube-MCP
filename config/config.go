package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	YouTubeAPI            string `json:"YOUTUBE_API"`
	YouTubeRefreshToken   string `json:"YOUTUBE_REFRESH_TOKEN"`
	ChannelHandle         string `json:"ChannelHandle"`
	YOUTUBE_CLIENT_ID     string `json:"YOUTUBE_CLIENT_ID"`
	YOUTUBE_CLIENT_SECRET string `json:"YOUTUBE_CLIENT_SECRET"`
	Competitors           bool   `json:"ALLOW_COMPETITORS"`
	Workspace             bool   `json:"ALLOW_WORKSPACE"`
}

var cfg *Config
var ConfigFile = "config.json"
var CompetitorsFile = "competitors.json"
var TempFolder = "/temp" //used for reach data, ect... (data that shouldnt be saved / marked for delete)

func GetConfigDir() (string, error) {
	appData, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	configDir := filepath.Join(appData, "/YouTube-MCP")
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		os.MkdirAll(configDir, 0755)
	}

	return configDir, nil
}

func GetTempDir() (string, error) {
	dir, err := GetConfigDir()
	if err != nil {
		return "", err
	}

	workspaceDir := filepath.Join(dir, TempFolder)
	if _, err := os.Stat(workspaceDir); os.IsNotExist(err) {
		os.MkdirAll(workspaceDir, 0755)
	}

	return workspaceDir, nil
}

// Load from %appdata%/YouTube-MCP/config.json
// or create it and tell user to set the params
func LoadConfig() {
	configDir, err := GetConfigDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR Trying to look for appdata path: %v", err.Error())
		os.Exit(1)
	}

	configFile := filepath.Join(configDir, ConfigFile)

	//make the folder if does not exist
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		os.MkdirAll(configDir, 0755)
	}

	//does not exist
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		defaultCfg := Config{}

		bytes, _ := json.MarshalIndent(defaultCfg, "", "  ")

		err := os.WriteFile(configFile, bytes, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: Could not create config file: %v\n", err)
			os.Exit(1)
		}

		fmt.Fprintf(os.Stderr, "\n[CONFIG REQUIRED]\n")
		fmt.Fprintf(os.Stderr, "A default config file has been created at:\n%s\n", configFile)
		fmt.Fprintf(os.Stderr, "Please open this file, add your API keys, and restart the server.\n\n")
		fmt.Fprintf(os.Stderr, "Use the token-getter to get a token for the 'YOUTUBE_REFRESH_TOKEN' after updating your keys..\n\n")
		os.Exit(0)
	}

	file, err := os.ReadFile(configFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: Could not read config file: %v\n", err)
		os.Exit(1)
	}

	if err := json.Unmarshal(file, &cfg); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: Invalid JSON in config file: %v\n", err)
		os.Exit(1)
	}

	// program expects channel handle with '@'
	// program allows config to have or not to have
	// YouTube only allows '@' at the start
	if !strings.Contains(cfg.ChannelHandle, "@") {
		cfg.ChannelHandle = "@" + cfg.ChannelHandle
	}
}

func GetConfig() *Config {
	return cfg
}
