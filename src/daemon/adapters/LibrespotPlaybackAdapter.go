// LibrespotPlaybackAdapter implements PlaybackPort using Spotify Web API
// to control playback on the librespot Spotify Connect device.
package adapters

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"niri-spotify-daemon/config"
)

type LibrespotPlaybackAdapter struct {
	config         *config.Config
	spotifyAdapter *SpotifyWebApiAdapter
	httpClient     *http.Client
	deviceID       string // cached device ID for the configured librespot device
}

type spotifyDevice struct {
	ID            string `json:"id"`
	IsActive      bool   `json:"is_active"`
	IsPrivate     bool   `json:"is_private_session"`
	IsRestricted  bool   `json:"is_restricted"`
	Name          string `json:"name"`
	Type          string `json:"type"`
	VolumePercent int    `json:"volume_percent"`
}

type spotifyDevicesResponse struct {
	Devices []spotifyDevice `json:"devices"`
}

type spotifyPlayRequest struct {
	Uris []string `json:"uris,omitempty"`
}

func NewLibrespotPlaybackAdapter(cfg *config.Config, spotifyAdapter *SpotifyWebApiAdapter) *LibrespotPlaybackAdapter {
	return &LibrespotPlaybackAdapter{
		config:         cfg,
		spotifyAdapter: spotifyAdapter,
		httpClient:     &http.Client{Timeout: 10 * time.Second},
	}
}

func (a *LibrespotPlaybackAdapter) ensureDeviceSelected() error {
	if a.deviceID != "" {
		return nil // already have a device
	}

	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		if err := a.refreshDeviceID(); err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt+1) * 500 * time.Millisecond)
			continue
		}
		return nil
	}

	return lastErr
}

func (a *LibrespotPlaybackAdapter) refreshDeviceID() error {
	a.deviceID = ""

	accessToken, err := a.spotifyAdapter.GetAccessToken()
	if err != nil {
		return fmt.Errorf("get access token: %w", err)
	}

	req, err := http.NewRequest("GET", "https://api.spotify.com/v1/me/player/devices", nil)
	if err != nil {
		return fmt.Errorf("create devices request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("fetch devices: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("devices request failed: %s", string(body))
	}

	var devicesResp spotifyDevicesResponse
	if err := json.NewDecoder(resp.Body).Decode(&devicesResp); err != nil {
		return fmt.Errorf("decode devices: %w", err)
	}

	// Find our librespot device by name. Spotify normalizes librespot device
	// types differently across clients, so name is the stable contract here.
	for _, device := range devicesResp.Devices {
		if device.Name == a.config.LibrespotName {
			a.deviceID = device.ID
			return nil
		}
	}

	return fmt.Errorf("librespot device %q not found in available devices", a.config.LibrespotName)
}

func (a *LibrespotPlaybackAdapter) makePlaybackRequest(method string, endpoint string, body interface{}) error {
	accessToken, err := a.spotifyAdapter.GetAccessToken()
	if err != nil {
		return fmt.Errorf("get access token: %w", err)
	}

	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequest(method, "https://api.spotify.com/v1/me/player/"+endpoint, reqBody)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("playback request failed: %s", string(body))
	}

	return nil
}

func (a *LibrespotPlaybackAdapter) deviceEndpoint(endpoint string) string {
	separator := "?"
	if strings.Contains(endpoint, "?") {
		separator = "&"
	}
	return endpoint + separator + "device_id=" + url.QueryEscape(a.deviceID)
}

func (a *LibrespotPlaybackAdapter) Play(uri string, deviceID string) error {
	if err := a.ensureDeviceSelected(); err != nil {
		return fmt.Errorf("ensure device selected: %w", err)
	}

	// If a specific deviceID is provided, use it instead of the cached one
	targetDeviceID := a.deviceID
	if deviceID != "" {
		targetDeviceID = deviceID
	}

	request := spotifyPlayRequest{
		Uris: []string{uri},
	}

	endpoint := "play?device_id=" + url.QueryEscape(targetDeviceID)
	if err := a.makePlaybackRequest("PUT", endpoint, request); err != nil {
		if strings.Contains(err.Error(), "Device not found") && deviceID == "" {
			if refreshErr := a.refreshDeviceID(); refreshErr != nil {
				return fmt.Errorf("refresh device after stale device id: %w; original error: %v", refreshErr, err)
			}

			endpoint = "play?device_id=" + url.QueryEscape(a.deviceID)
			return a.makePlaybackRequest("PUT", endpoint, request)
		}

		return err
	}

	return nil
}

func (a *LibrespotPlaybackAdapter) Resume() error {
	if err := a.ensureDeviceSelected(); err != nil {
		return fmt.Errorf("ensure device selected: %w", err)
	}

	return a.makePlaybackRequest("PUT", a.deviceEndpoint("play"), nil)
}

func (a *LibrespotPlaybackAdapter) Pause() error {
	if err := a.ensureDeviceSelected(); err != nil {
		return fmt.Errorf("ensure device selected: %w", err)
	}

	return a.makePlaybackRequest("PUT", a.deviceEndpoint("pause"), nil)
}

func (a *LibrespotPlaybackAdapter) Seek(positionMs int) error {
	if err := a.ensureDeviceSelected(); err != nil {
		return fmt.Errorf("ensure device selected: %w", err)
	}

	return a.makePlaybackRequest("PUT", a.deviceEndpoint(fmt.Sprintf("seek?position_ms=%d", positionMs)), nil)
}

func (a *LibrespotPlaybackAdapter) Next() error {
	if err := a.ensureDeviceSelected(); err != nil {
		return fmt.Errorf("ensure device selected: %w", err)
	}

	return a.makePlaybackRequest("POST", a.deviceEndpoint("next"), nil)
}

func (a *LibrespotPlaybackAdapter) Prev() error {
	if err := a.ensureDeviceSelected(); err != nil {
		return fmt.Errorf("ensure device selected: %w", err)
	}

	return a.makePlaybackRequest("POST", a.deviceEndpoint("previous"), nil)
}

func (a *LibrespotPlaybackAdapter) SetVolume(volume float64) error {
	if err := a.ensureDeviceSelected(); err != nil {
		return fmt.Errorf("ensure device selected: %w", err)
	}

	// Convert 0.0-1.0 to 0-100
	volumePercent := int(volume * 100)
	if volumePercent < 0 {
		volumePercent = 0
	}
	if volumePercent > 100 {
		volumePercent = 100
	}

	return a.makePlaybackRequest("PUT", a.deviceEndpoint(fmt.Sprintf("volume?volume_percent=%d", volumePercent)), nil)
}
