// MockCatalogAdapter implements CatalogPort for testing
package adapters

import (
	"niri-spotify-daemon/domain"
)

type MockCatalogAdapter struct {
}

func NewMockCatalogAdapter() *MockCatalogAdapter {
	return &MockCatalogAdapter{}
}

func (m *MockCatalogAdapter) Search(query string, types []string, limit int, offset int) (*domain.SearchResult, error) {
	// Return mock search results
	result := &domain.SearchResult{
		Tracks: []domain.Track{
			{
				ID:         "1",
				Title:      "Mock Track 1 - " + query,
				Artists:    []domain.Artist{{ID: "1", Name: "Mock Artist"}},
				Album:      domain.Album{ID: "1", Title: "Mock Album", ArtURL: ""},
				DurationMs: 180000,
				URI:        "spotify:track:1",
			},
		},
		Albums: []domain.Album{
			{
				ID:      "1",
				Title:   "Mock Album - " + query,
				Artists: []domain.Artist{{ID: "1", Name: "Mock Artist"}},
				ArtURL:  "",
				URI:     "spotify:album:1",
			},
		},
		Artists: []domain.Artist{
			{
				ID:   "1",
				Name: "Mock Artist - " + query,
				URI:  "spotify:artist:1",
			},
		},
	}
	result.TotalCounts.Tracks = len(result.Tracks)
	result.TotalCounts.Albums = len(result.Albums)
	result.TotalCounts.Artists = len(result.Artists)
	return result, nil
}
