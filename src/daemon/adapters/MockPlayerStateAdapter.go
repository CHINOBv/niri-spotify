// MockPlayerStateAdapter implements PlayerStatePort for testing
package adapters

import (
	"niri-spotify-daemon/domain"
)

type MockPlayerStateAdapter struct {
	state       *domain.PlayerState
	subscribers []func(*domain.PlayerState)
}

func NewMockPlayerStateAdapter() *MockPlayerStateAdapter {
	return &MockPlayerStateAdapter{
		state: &domain.PlayerState{
			IsPlaying: false,
			Track: &domain.Track{
				ID:         "1",
				Title:      "Mock Track",
				Artists:    []domain.Artist{{ID: "1", Name: "Mock Artist"}},
				Album:      domain.Album{ID: "1", Title: "Mock Album", ArtURL: ""},
				DurationMs: 180000,
				URI:        "spotify:track:1",
			},
			PositionMs: 0,
			DurationMs: 180000,
			CanSeek:    true,
			CanPrev:    true,
			CanNext:    true,
			Volume:     0.5,
		},
	}
}

func (m *MockPlayerStateAdapter) CurrentState() (*domain.PlayerState, error) {
	return m.state, nil
}

func (m *MockPlayerStateAdapter) Subscribe(handler func(*domain.PlayerState)) func() {
	m.subscribers = append(m.subscribers, handler)
	idx := len(m.subscribers) - 1
	// Send current state immediately
	handler(m.state)
	return func() {
		if idx >= 0 && idx < len(m.subscribers) {
			m.subscribers = append(m.subscribers[:idx], m.subscribers[idx+1:]...)
		}
	}
}
