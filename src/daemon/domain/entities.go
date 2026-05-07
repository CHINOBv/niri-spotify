// Domain entities for Spotify player
package domain

type Track struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Artists    []Artist `json:"artists"`
	Album      Album    `json:"album"`
	DurationMs int      `json:"duration_ms"`
	URI        string   `json:"uri"`
}

type Album struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Artists []Artist `json:"artists"`
	ArtURL  string   `json:"art_url"`
	URI     string   `json:"uri"`
}

type Artist struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URI  string `json:"uri"`
}

type PlayerState struct {
	IsPlaying  bool    `json:"is_playing"`
	Track      *Track  `json:"track,omitempty"`
	PositionMs int     `json:"position_ms"`
	DurationMs int     `json:"duration_ms"`
	CanSeek    bool    `json:"can_seek"`
	CanPrev    bool    `json:"can_prev"`
	CanNext    bool    `json:"can_next"`
	Volume     float64 `json:"volume"`
}

type SearchResult struct {
	Tracks      []Track  `json:"tracks"`
	Albums      []Album  `json:"albums"`
	Artists     []Artist `json:"artists"`
	TotalCounts struct {
		Tracks  int `json:"tracks"`
		Albums  int `json:"albums"`
		Artists int `json:"artists"`
	} `json:"total_counts"`
}
