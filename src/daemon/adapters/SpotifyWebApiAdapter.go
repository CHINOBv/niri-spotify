// Spotify Web API adapter implementing AuthPort and CatalogPort.
package adapters

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"niri-spotify-daemon/config"
	"niri-spotify-daemon/domain"
	"niri-spotify-daemon/ports"
)

type SpotifyWebApiAdapter struct {
	config          *config.Config
	httpClient      *http.Client
	tokenStore      ports.TokenStorePort
	stateStore      map[string]pkceState
	redirectURI     string
	searchCache     *SearchCache
	OnAuthenticated func()
}

type pkceState struct {
	codeVerifier string
	expiresAt    time.Time
}

type spotifyTokens struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
}

type spotifySearchResponse struct {
	Tracks struct {
		Items []spotifyTrack `json:"items"`
	} `json:"tracks"`
}

type spotifyTrack struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	Artists    []spotifyArtist `json:"artists"`
	Album      spotifyAlbum    `json:"album"`
	DurationMs int             `json:"duration_ms"`
	URI        string          `json:"uri"`
}

type spotifyArtist struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URI  string `json:"uri"`
}

type spotifyAlbum struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Artists []spotifyArtist `json:"artists"`
	Images  []struct {
		URL string `json:"url"`
	} `json:"images"`
	URI string `json:"uri"`
}

func NewSpotifyWebApiAdapter(cfg *config.Config, tokenStore ports.TokenStorePort) *SpotifyWebApiAdapter {
	return &SpotifyWebApiAdapter{
		config:      cfg,
		httpClient:  &http.Client{},
		tokenStore:  tokenStore,
		stateStore:  make(map[string]pkceState),
		redirectURI: "http://127.0.0.1:8080/oauth/callback",
		searchCache: NewSearchCache(5 * time.Minute),
	}
}

func (a *SpotifyWebApiAdapter) Login() (string, error) {
	verifier := a.generateCodeVerifier()
	challenge := a.generateCodeChallenge(verifier)
	a.stateStore[verifier] = pkceState{codeVerifier: verifier, expiresAt: time.Now().Add(10 * time.Minute)}

	authURL := fmt.Sprintf(
		"https://accounts.spotify.com/authorize?response_type=code&client_id=%s&scope=%s&redirect_uri=%s&code_challenge_method=S256&code_challenge=%s&state=%s",
		a.config.SpotifyClientID,
		url.QueryEscape("user-read-private user-read-email user-read-playback-state user-modify-playback-state streaming"),
		url.QueryEscape(a.redirectURI),
		challenge,
		verifier,
	)
	return authURL, nil
}

func (a *SpotifyWebApiAdapter) HandleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	pkceState, exists := a.stateStore[state]
	if code == "" || !exists || time.Now().After(pkceState.expiresAt) {
		http.Error(w, "invalid OAuth callback", http.StatusBadRequest)
		return
	}

	tokens, err := a.exchangeCodeForTokens(code, pkceState.codeVerifier)
	if err != nil {
		http.Error(w, "failed to exchange token", http.StatusInternalServerError)
		return
	}
	delete(a.stateStore, state)

	if err := a.saveTokens(tokens); err != nil {
		http.Error(w, "failed to save token", http.StatusInternalServerError)
		return
	}
	if a.OnAuthenticated != nil {
		go a.OnAuthenticated()
	}
	_, _ = w.Write([]byte("Spotify login complete. You can close this tab."))
}

func (a *SpotifyWebApiAdapter) GetAccessToken() (string, error) {
	token, err := a.tokenStore.Load()
	if err != nil {
		return "", err
	}
	if token == nil {
		return "", fmt.Errorf("no valid token available")
	}
	if token.AccessToken != "" && time.Now().Before(time.Unix(token.ExpiresAt, 0).Add(-5*time.Minute)) {
		return token.AccessToken, nil
	}
	if token.RefreshToken == "" {
		return "", fmt.Errorf("no refresh token available")
	}

	tokens, err := a.refreshToken(token.RefreshToken)
	if err != nil {
		return "", err
	}
	if err := a.saveTokens(tokens); err != nil {
		return "", err
	}
	return tokens.AccessToken, nil
}

func (a *SpotifyWebApiAdapter) RefreshToken() error {
	_, err := a.GetAccessToken()
	if err != nil {
		_ = a.tokenStore.Clear()
	}
	return err
}

func (a *SpotifyWebApiAdapter) Logout() error {
	return a.tokenStore.Clear()
}

func (a *SpotifyWebApiAdapter) Search(query string, types []string, limit int, offset int) (*domain.SearchResult, error) {
	if cached, ok := a.searchCache.Get(query, limit, offset); ok {
		return cached, nil
	}

	accessToken, err := a.GetAccessToken()
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("GET", fmt.Sprintf("https://api.spotify.com/v1/search?q=%s&type=track&limit=%d&offset=%d", url.QueryEscape(query), limit, offset), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("search failed: %s", string(body))
	}

	var searchResp spotifySearchResponse
	if err := json.Unmarshal(body, &searchResp); err != nil {
		return nil, err
	}
	result := mapSearchResponse(searchResp)
	a.searchCache.Set(query, limit, offset, result)
	return result, nil
}

func (a *SpotifyWebApiAdapter) exchangeCodeForTokens(code, verifier string) (*spotifyTokens, error) {
	data := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {a.redirectURI}, "client_id": {a.config.SpotifyClientID}, "code_verifier": {verifier}}
	return a.postTokenForm(data)
}

func (a *SpotifyWebApiAdapter) refreshToken(refreshToken string) (*spotifyTokens, error) {
	data := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refreshToken}, "client_id": {a.config.SpotifyClientID}}
	return a.postTokenForm(data)
}

func (a *SpotifyWebApiAdapter) postTokenForm(data url.Values) (*spotifyTokens, error) {
	req, err := http.NewRequest("POST", "https://accounts.spotify.com/api/token", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token request failed: %s", string(body))
	}
	var tokens spotifyTokens
	if err := json.Unmarshal(body, &tokens); err != nil {
		return nil, err
	}
	return &tokens, nil
}

func (a *SpotifyWebApiAdapter) saveTokens(tokens *spotifyTokens) error {
	return a.tokenStore.Save(&domain.Token{AccessToken: tokens.AccessToken, RefreshToken: tokens.RefreshToken, ExpiresAt: time.Now().Add(time.Duration(tokens.ExpiresIn) * time.Second).Unix(), TokenType: tokens.TokenType})
}

func (a *SpotifyWebApiAdapter) generateCodeVerifier() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(b)
}

func (a *SpotifyWebApiAdapter) generateCodeChallenge(verifier string) string {
	hash := sha256.Sum256([]byte(verifier))
	return base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(hash[:])
}

func mapSearchResponse(searchResp spotifySearchResponse) *domain.SearchResult {
	result := &domain.SearchResult{Tracks: make([]domain.Track, len(searchResp.Tracks.Items))}
	for i, spotifyTrack := range searchResp.Tracks.Items {
		artists := make([]domain.Artist, 0, len(spotifyTrack.Artists))
		for _, spotifyArtist := range spotifyTrack.Artists {
			artists = append(artists, domain.Artist{ID: spotifyArtist.ID, Name: spotifyArtist.Name, URI: spotifyArtist.URI})
		}
		artURL := ""
		if len(spotifyTrack.Album.Images) > 0 {
			artURL = spotifyTrack.Album.Images[0].URL
		}
		result.Tracks[i] = domain.Track{ID: spotifyTrack.ID, Title: spotifyTrack.Name, Artists: artists, Album: domain.Album{ID: spotifyTrack.Album.ID, Title: spotifyTrack.Album.Name, Artists: artists, ArtURL: artURL, URI: spotifyTrack.Album.URI}, DurationMs: spotifyTrack.DurationMs, URI: spotifyTrack.URI}
	}
	result.TotalCounts.Tracks = len(result.Tracks)
	return result
}
