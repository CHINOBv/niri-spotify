// Configuration for the daemon
package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	ListenAddress          string  `json:"listen_address"`
	SpotifyClientID        string  `json:"spotify_client_id"`
	SpotifyClientSecret    string  `json:"spotify_client_secret"`
	LogLevel               string  `json:"log_level"`
	LibrespotBinary        string  `json:"librespot_binary"`
	LibrespotName          string  `json:"librespot_name"`
	LibrespotDeviceType    string  `json:"librespot_device_type"`
	LibrespotCachePath     string  `json:"librespot_cache_path"`
	LibrespotInitialVolume float64 `json:"librespot_initial_volume"`
}

func Load() (*Config, error) {
	// For now, use environment variables or defaults
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		configDir = filepath.Join(os.Getenv("HOME"), ".config", "niri-spotify-daemon")
	}
	_ = loadEnvFile(filepath.Join(configDir, "env"))

	// Default config for development
	return &Config{
		ListenAddress:          ":8080", // TODO: Unix socket
		SpotifyClientID:        os.Getenv("SPOTIFY_CLIENT_ID"),
		SpotifyClientSecret:    os.Getenv("SPOTIFY_CLIENT_SECRET"),
		LogLevel:               "info",
		LibrespotBinary:        getEnvOrDefault("LIBRESPOT_BINARY", "librespot"),
		LibrespotName:          getEnvOrDefault("LIBRESPOT_NAME", "niri-spotify"),
		LibrespotDeviceType:    getEnvOrDefault("LIBRESPOT_DEVICE_TYPE", "speaker"),
		LibrespotCachePath:     getEnvOrDefault("LIBRESPOT_CACHE_PATH", filepath.Join(configDir, "cache")),
		LibrespotInitialVolume: 0.7,
	}, nil
}

func loadEnvFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, value)
		}
	}
	return scanner.Err()
}

func getEnvOrDefault(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
