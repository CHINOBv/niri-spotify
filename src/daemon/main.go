// Main daemon entry point
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"niri-spotify-daemon/adapters"
	"niri-spotify-daemon/config"
	"niri-spotify-daemon/domain"
	"niri-spotify-daemon/ports"
	"niri-spotify-daemon/usecases"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Setup router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Setup dependencies
	tokenStorePort, err := adapters.NewSecretServiceAdapter("niri-spotify-daemon")
	if err != nil {
		log.Fatalf("Failed to create token store: %v", err)
	}

	spotifyAdapter := adapters.NewSpotifyWebApiAdapter(cfg, tokenStorePort)
	var librespotMu sync.Mutex
	var librespotProcess *adapters.LibrespotProcessAdapter
	startLibrespot := func() {
		librespotMu.Lock()
		defer librespotMu.Unlock()
		if librespotProcess != nil && librespotProcess.IsRunning() {
			return
		}
		accessToken, tokenErr := spotifyAdapter.GetAccessToken()
		if tokenErr != nil {
			log.Printf("Warning: Spotify token unavailable; librespot not started yet: %v", tokenErr)
			return
		}
		process := adapters.NewLibrespotProcessAdapter(adapters.LibrespotConfig{
			BinaryPath:  cfg.LibrespotBinary,
			Name:        cfg.LibrespotName,
			DeviceType:  cfg.LibrespotDeviceType,
			CachePath:   cfg.LibrespotCachePath,
			Volume:      cfg.LibrespotInitialVolume,
			AccessToken: accessToken,
		})
		if err := process.Start(); err != nil {
			log.Printf("Warning: failed to start librespot: %v", err)
			return
		}
		librespotProcess = process
	}
	spotifyAdapter.OnAuthenticated = startLibrespot

	// Start librespot immediately if a token already exists. Otherwise OAuth callback starts it.
	startLibrespot()

	// Wire use cases
	searchCatalog := usecases.NewSearchCatalogUseCase(spotifyAdapter)

	// Create playback adapter - use LibrespotPlaybackAdapter if librespot is running, otherwise fall back to mock
	var playbackAdapter ports.PlaybackPort = adapters.NewMockPlaybackAdapter()
	if librespotProcess != nil && librespotProcess.IsRunning() {
		playbackAdapter = adapters.NewLibrespotPlaybackAdapter(cfg, spotifyAdapter)
	}

	playTrack := usecases.NewPlayTrackUseCase(playbackAdapter)
	_ = usecases.NewRefreshTokenUseCase(spotifyAdapter, tokenStorePort)

	// Create player state adapter
	playerStateAdapter := adapters.NewSpotifyPlayerStateAdapter(cfg, tokenStorePort, spotifyAdapter)
	playerStateAdapter.Start()
	defer playerStateAdapter.Stop()

	// Create and start MPRIS adapter
	mprisAdapter := adapters.NewMprisAdapter(playerStateAdapter, playbackAdapter)
	if err := mprisAdapter.Start(); err != nil {
		log.Printf("Warning: Failed to start MPRIS adapter: %v", err)
		// Continue without MPRIS - it's optional
	} else {
		defer mprisAdapter.Close()
	}

	// Setup HTTP routes for OAuth
	r.Get("/login", func(w http.ResponseWriter, r *http.Request) {
		authURL, err := spotifyAdapter.Login()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, authURL, http.StatusFound)
	})

	r.Get("/logout", func(w http.ResponseWriter, r *http.Request) {
		if err := spotifyAdapter.Logout(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Write([]byte("Logged out"))
	})

	r.Get("/auth/status", func(w http.ResponseWriter, r *http.Request) {
		_, err := spotifyAdapter.GetAccessToken()
		if err != nil {
			w.Write([]byte(`{"status": "needs_login"}`))
			return
		}
		w.Write([]byte(`{"status": "authenticated"}`))
	})

	r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
		// Get user info from Spotify Web API
		accessToken, err := spotifyAdapter.GetAccessToken()
		if err != nil {
			http.Error(w, "not authenticated", http.StatusUnauthorized)
			return
		}

		req, err := http.NewRequest("GET", "https://api.spotify.com/v1/me", nil)
		if err != nil {
			http.Error(w, fmt.Sprintf("create request: %v", err), http.StatusInternalServerError)
			return
		}
		req.Header.Set("Authorization", "Bearer "+accessToken)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			http.Error(w, fmt.Sprintf("fetch user info: %v", err), http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			http.Error(w, fmt.Sprintf("user info request failed: %s", string(body)), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	})

	r.Get("/player/state", func(w http.ResponseWriter, r *http.Request) {
		// Get current player state from Spotify Web API
		accessToken, err := spotifyAdapter.GetAccessToken()
		if err != nil {
			http.Error(w, fmt.Sprintf("get access token: %v", err), http.StatusUnauthorized)
			return
		}

		req, err := http.NewRequest("GET", "https://api.spotify.com/v1/me/player", nil)
		if err != nil {
			http.Error(w, fmt.Sprintf("create request: %v", err), http.StatusInternalServerError)
			return
		}
		req.Header.Set("Authorization", "Bearer "+accessToken)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			http.Error(w, fmt.Sprintf("fetch player state: %v", err), http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		// Handle 204 No Content (no active playback)
		if resp.StatusCode == http.StatusNoContent {
			// Return a valid state with is_playing: false and no track
			state := map[string]interface{}{
				"is_playing":  false,
				"track":       nil,
				"position_ms": 0,
				"duration_ms": 0,
				"can_seek":    false,
				"can_prev":    false,
				"can_next":    false,
				"volume":      0.0,
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(state)
			return
		}

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			http.Error(w, fmt.Sprintf("player state request failed: %s", string(body)), http.StatusInternalServerError)
			return
		}

		// Parse Spotify's player state response and map to our domain structure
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
			http.Error(w, fmt.Sprintf("parse player state: %v", err), http.StatusInternalServerError)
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

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(state)
	})

	r.Get("/oauth/callback", spotifyAdapter.HandleCallback)

	// Setup HTTP routes
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		status := map[string]interface{}{
			"daemon": "ok",
		}
		if librespotProcess != nil && librespotProcess.IsRunning() {
			status["librespot"] = "running"
		} else {
			status["librespot"] = "not_running"
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(status)
	})

	r.Get("/player/devices", func(w http.ResponseWriter, r *http.Request) {
		// List available Spotify devices - useful for debugging
		accessToken, err := spotifyAdapter.GetAccessToken()
		if err != nil {
			http.Error(w, fmt.Sprintf("get access token: %v", err), http.StatusUnauthorized)
			return
		}

		req, err := http.NewRequest("GET", "https://api.spotify.com/v1/me/player/devices", nil)
		if err != nil {
			http.Error(w, fmt.Sprintf("create request: %v", err), http.StatusInternalServerError)
			return
		}
		req.Header.Set("Authorization", "Bearer "+accessToken)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			http.Error(w, fmt.Sprintf("fetch devices: %v", err), http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	})

	r.Get("/search", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("q")
		result, err := searchCatalog.Execute(query)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})

	r.Post("/player/play", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			URI string `json:"uri"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "expected JSON body", http.StatusBadRequest)
			return
		}
		if request.URI == "" {
			err := playbackAdapter.Resume()
			if err != nil {
				log.Printf("resume failed: %v", err)
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			playerStateAdapter.SetPlayingOptimistic(true)
			w.Write([]byte("Playing"))
			return
		}

		err := playTrack.Execute(request.URI)
		if err != nil {
			log.Printf("play track failed for %q: %v", request.URI, err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		playerStateAdapter.SetPlayingOptimistic(true)
		go func() {
			time.Sleep(750 * time.Millisecond)
			playerStateAdapter.RefreshNow()
			playerStateAdapter.SetPlayingOptimistic(true)
		}()
		w.Write([]byte("Playing"))
	})

	r.Post("/player/pause", func(w http.ResponseWriter, r *http.Request) {
		err := playbackAdapter.Pause()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		playerStateAdapter.SetPlayingOptimistic(false)
		w.Write([]byte("Paused"))
	})

	r.Post("/player/next", func(w http.ResponseWriter, r *http.Request) {
		err := playbackAdapter.Next()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Write([]byte("Next"))
	})

	r.Post("/player/previous", func(w http.ResponseWriter, r *http.Request) {
		err := playbackAdapter.Prev()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Write([]byte("Previous"))
	})

	r.Post("/player/seek", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			PositionMs int `json:"position_ms"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "expected JSON body with position_ms", http.StatusBadRequest)
			return
		}
		err := playbackAdapter.Seek(request.PositionMs)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		playerStateAdapter.SetPositionOptimistic(request.PositionMs)
		w.Write([]byte("Seeked"))
	})

	r.Post("/player/volume", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			VolumePercent int `json:"volume_percent"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "expected JSON body with volume_percent", http.StatusBadRequest)
			return
		}
		// Convert percentage to 0.0-1.0 range
		volume := float64(request.VolumePercent) / 100.0
		err := playbackAdapter.SetVolume(volume)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Write([]byte("Volume set"))
	})

	// Start server
	server := &http.Server{
		Addr:    cfg.ListenAddress,
		Handler: r,
	}

	go func() {
		log.Printf("Starting daemon on %s", cfg.ListenAddress)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down...")

	// Stop librespot first.
	if librespotProcess != nil {
		if err := librespotProcess.Stop(); err != nil {
			log.Printf("Error stopping librespot: %v", err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Shutdown error: %v", err)
	}
}
