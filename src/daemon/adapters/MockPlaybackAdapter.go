// MockPlaybackAdapter implements PlaybackPort for testing
package adapters

type MockPlaybackAdapter struct {
	isPlaying    bool
	currentTrack string
	positionMs   int
	volume       float64
}

func NewMockPlaybackAdapter() *MockPlaybackAdapter {
	return &MockPlaybackAdapter{
		isPlaying: false,
		volume:    0.5,
	}
}

func (m *MockPlaybackAdapter) Play(uri string, deviceID string) error {
	m.isPlaying = true
	m.currentTrack = uri
	m.positionMs = 0
	return nil
}

func (m *MockPlaybackAdapter) Resume() error {
	m.isPlaying = true
	return nil
}

func (m *MockPlaybackAdapter) Pause() error {
	m.isPlaying = false
	return nil
}

func (m *MockPlaybackAdapter) Seek(positionMs int) error {
	m.positionMs = positionMs
	return nil
}

func (m *MockPlaybackAdapter) Next() error {
	// Simulate next track
	return nil
}

func (m *MockPlaybackAdapter) Prev() error {
	// Simulate previous track
	return nil
}

func (m *MockPlaybackAdapter) SetVolume(volume float64) error {
	m.volume = volume
	return nil
}
