package adapters

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"niri-spotify-daemon/config"
	"niri-spotify-daemon/domain"
	"niri-spotify-daemon/ports"
)

// SpotifyPlayerStateAdapter implements PlayerStatePort by polling Spotify Web API
type SpotifyPlayerStateAdapter struct {
	config            *config.Config
	tokenStore        ports.TokenStorePort
	spotifyAdapter    *SpotifyWebApiAdapter
	state             *domain.PlayerState
	stateMutex        sync.RWMutex
	subscribers       []func(*domain.PlayerState)
	subscribersMutex  sync.Mutex
	pollInterval      time.Duration
	ctx               context.Context
	cancel            context.CancelFunc
	pollTimer         *time.Timer
	pollMutex         sync.Mutex
	optimisticMu      sync.Mutex
	optimisticPlaying *bool
	lastTrackID       string
	lastPositionMs    int
	lastObservedAt    time.Time
}

// NewSpotifyPlayerStateAdapter creates a new Spotify player state adapter
func NewSpotifyPlayerStateAdapter(config *config.Config, tokenStore ports.TokenStorePort, spotifyAdapter *SpotifyWebApiAdapter) *SpotifyPlayerStateAdapter {
	return &SpotifyPlayerStateAdapter{
		config:         config,
		tokenStore:     tokenStore,
		spotifyAdapter: spotifyAdapter,
		pollInterval:   5 * time.Second,
	}
}

// Start begins polling the Spotify API for player state
func (s *SpotifyPlayerStateAdapter) Start() {
	s.ctx, s.cancel = context.WithCancel(context.Background())
	s.startPolling()
}

// Stop stops the polling
func (s *SpotifyPlayerStateAdapter) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
	s.pollMutex.Lock()
	defer s.pollMutex.Unlock()
	if s.pollTimer != nil {
		s.pollTimer.Stop()
	}
}

// startPolling starts the polling timer
func (s *SpotifyPlayerStateAdapter) startPolling() {
	s.pollMutex.Lock()
	defer s.pollMutex.Unlock()

	if s.pollTimer != nil {
		s.pollTimer.Stop()
	}

	// Update state immediately
	s.updateState()

	// Start polling timer
	s.pollTimer = time.AfterFunc(s.pollInterval, func() {
		select {
		case <-s.ctx.Done():
			return
		default:
			s.updateState()
			s.startPolling() // Restart timer
		}
	})
}

// updateState fetches the current player state from Spotify Web API
func (s *SpotifyPlayerStateAdapter) updateState() {
	accessToken, err := s.spotifyAdapter.GetAccessToken()
	if err != nil {
		log.Printf("Failed to get access token for player state: %v", err)
		return
	}

	req, err := http.NewRequest("GET", "https://api.spotify.com/v1/me/player", nil)
	if err != nil {
		log.Printf("Failed to create player state request: %v", err)
		return
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Failed to fetch player state: %v", err)
		return
	}
	defer resp.Body.Close()

	// Handle 204 No Content (no active playback)
	if resp.StatusCode == http.StatusNoContent {
		s.setState(&domain.PlayerState{
			IsPlaying:  false,
			Track:      nil,
			PositionMs: 0,
			DurationMs: 0,
			CanSeek:    false,
			CanPrev:    false,
			CanNext:    false,
			Volume:     0.0,
		})
		return
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("Player state request failed with status %d: %s", resp.StatusCode, string(body))
		return
	}

	// Parse Spotify's player state response
	var spotifyState struct {
		IsPlaying bool `json:"is_playing"`
		Actions   struct {
			Disallows struct {
				Seeking      bool `json:"seeking"`
				SkippingNext bool `json:"skipping_next"`
				SkippingPrev bool `json:"skipping_prev"`
			} `json:"disallows"`
		} `json:"actions"`
		Device struct {
			VolumePercent int `json:"volume_percent"`
		} `json:"device"`
		Item struct {
			ID      string `json:"id"`
			Name    string `json:"name"`
			Artists []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
				URI  string `json:"uri"`
			} `json:"artists"`
			Album struct {
				ID      string `json:"id"`
				Name    string `json:"name"`
				Artists []struct {
					ID   string `json:"id"`
					Name string `json:"name"`
					URI  string `json:"uri"`
				} `json:"artists"`
				Images []struct {
					URL string `json:"url"`
				} `json:"images"`
				URI string `json:"uri"`
			} `json:"album"`
			DurationMs int    `json:"duration_ms"`
			URI        string `json:"uri"`
		} `json:"item"`
		PositionMs int `json:"progress_ms"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&spotifyState); err != nil {
		log.Printf("Failed to parse player state: %v", err)
		return
	}

	// Map to our domain structure
	var track *domain.Track
	if spotifyState.Item.ID != "" {
		artists := make([]domain.Artist, 0, len(spotifyState.Item.Artists))
		for _, spotifyArtist := range spotifyState.Item.Artists {
			artists = append(artists, domain.Artist{ID: spotifyArtist.ID, Name: spotifyArtist.Name, URI: spotifyArtist.URI})
		}

		albumArtists := make([]domain.Artist, 0, len(spotifyState.Item.Album.Artists))
		for _, spotifyArtist := range spotifyState.Item.Album.Artists {
			albumArtists = append(albumArtists, domain.Artist{ID: spotifyArtist.ID, Name: spotifyArtist.Name, URI: spotifyArtist.URI})
		}

		artURL := ""
		if len(spotifyState.Item.Album.Images) > 0 {
			artURL = spotifyState.Item.Album.Images[0].URL
		}

		track = &domain.Track{
			ID:      spotifyState.Item.ID,
			Title:   spotifyState.Item.Name,
			Artists: artists,
			Album: domain.Album{
				ID:      spotifyState.Item.Album.ID,
				Title:   spotifyState.Item.Album.Name,
				Artists: albumArtists,
				ArtURL:  artURL,
				URI:     spotifyState.Item.Album.URI,
			},
			DurationMs: spotifyState.Item.DurationMs,
			URI:        spotifyState.Item.URI,
		}
	}

	state := domain.PlayerState{
		IsPlaying:  spotifyState.IsPlaying,
		Track:      track,
		PositionMs: spotifyState.PositionMs,
		DurationMs: 0,
		CanSeek:    !spotifyState.Actions.Disallows.Seeking,
		CanPrev:    !spotifyState.Actions.Disallows.SkippingPrev,
		CanNext:    !spotifyState.Actions.Disallows.SkippingNext,
		Volume:     float64(spotifyState.Device.VolumePercent) / 100.0,
	}
	if track != nil {
		state.DurationMs = track.DurationMs
	}
	s.inferPlaybackFromPosition(&state)
	s.applyOptimisticPlayback(&state)

	s.setState(&state)
}

func (s *SpotifyPlayerStateAdapter) inferPlaybackFromPosition(state *domain.PlayerState) {
	if state == nil || state.Track == nil {
		return
	}

	if s.lastTrackID == state.Track.ID && state.PositionMs > s.lastPositionMs {
		state.IsPlaying = true
	}

	s.lastTrackID = state.Track.ID
	s.lastPositionMs = state.PositionMs
	s.lastObservedAt = time.Now()
}

// setState updates the internal state and notifies subscribers
func (s *SpotifyPlayerStateAdapter) setState(state *domain.PlayerState) {
	s.stateMutex.Lock()
	defer s.stateMutex.Unlock()
	s.state = state

	s.subscribersMutex.Lock()
	defer s.subscribersMutex.Unlock()

	// Notify all subscribers
	for _, subscriber := range s.subscribers {
		subscriber(state)
	}
}

// CurrentState returns the current player state
func (s *SpotifyPlayerStateAdapter) CurrentState() (*domain.PlayerState, error) {
	s.stateMutex.RLock()
	defer s.stateMutex.RUnlock()
	return s.state, nil
}

// RefreshNow forces an immediate state fetch from Spotify.
func (s *SpotifyPlayerStateAdapter) RefreshNow() {
	s.updateState()
}

// SetPlayingOptimistic updates playback status immediately after a successful
// control command. Spotify's player endpoint can lag behind librespot events,
// so this keeps MPRIS responsive while the next poll catches up.
func (s *SpotifyPlayerStateAdapter) SetPlayingOptimistic(isPlaying bool) {
	s.stateMutex.RLock()
	state := clonePlayerState(s.state)
	s.stateMutex.RUnlock()

	if state == nil {
		state = &domain.PlayerState{}
	}
	state.IsPlaying = isPlaying
	s.optimisticMu.Lock()
	s.optimisticPlaying = &isPlaying
	s.optimisticMu.Unlock()
	s.setState(state)
}

// SetPositionOptimistic updates the cached position immediately after a
// successful seek. Spotify's player endpoint can lag behind librespot, and the
// UI should not snap back to the stale pre-seek position while waiting.
func (s *SpotifyPlayerStateAdapter) SetPositionOptimistic(positionMs int) {
	s.stateMutex.RLock()
	state := clonePlayerState(s.state)
	s.stateMutex.RUnlock()

	if state == nil {
		return
	}
	if positionMs < 0 {
		positionMs = 0
	}
	if state.DurationMs > 0 && positionMs > state.DurationMs {
		positionMs = state.DurationMs
	}
	state.PositionMs = positionMs
	s.lastTrackID = s.trackIDForState(state)
	s.lastPositionMs = positionMs
	s.lastObservedAt = time.Now()
	s.setState(state)
}

func (s *SpotifyPlayerStateAdapter) trackIDForState(state *domain.PlayerState) string {
	if state == nil || state.Track == nil {
		return ""
	}
	return state.Track.ID
}

func (s *SpotifyPlayerStateAdapter) applyOptimisticPlayback(state *domain.PlayerState) {
	s.optimisticMu.Lock()
	defer s.optimisticMu.Unlock()
	if s.optimisticPlaying == nil {
		return
	}
	state.IsPlaying = *s.optimisticPlaying
}

func clonePlayerState(state *domain.PlayerState) *domain.PlayerState {
	if state == nil {
		return nil
	}
	clone := *state
	return &clone
}

// Subscribe adds a subscriber to be notified when state changes
func (s *SpotifyPlayerStateAdapter) Subscribe(handler func(*domain.PlayerState)) func() {
	s.subscribersMutex.Lock()
	defer s.subscribersMutex.Unlock()

	s.subscribers = append(s.subscribers, handler)
	idx := len(s.subscribers) - 1

	// Send current state immediately
	s.stateMutex.RLock()
	if s.state != nil {
		handler(s.state)
	}
	s.stateMutex.RUnlock()

	return func() {
		s.subscribersMutex.Lock()
		defer s.subscribersMutex.Unlock()
		if idx >= 0 && idx < len(s.subscribers) {
			s.subscribers = append(s.subscribers[:idx], s.subscribers[idx+1:]...)
		}
	}
}
