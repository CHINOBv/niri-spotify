// Value objects for Spotify domain
package domain

type Token struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresAt    int64  `json:"expires_at"`
	TokenType    string `json:"token_type"`
}

type PlaybackPosition struct {
	PositionMs  int   `json:"position_ms"`
	TimestampMs int64 `json:"timestamp_ms"`
}
