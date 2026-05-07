// PlayTrack use case
package usecases

import (
	"niri-spotify-daemon/ports"
)

type PlayTrackUseCase struct {
	playbackPort ports.PlaybackPort
}

func NewPlayTrackUseCase(playbackPort ports.PlaybackPort) *PlayTrackUseCase {
	return &PlayTrackUseCase{playbackPort: playbackPort}
}

func (uc *PlayTrackUseCase) Execute(uri string) error {
	// For now, play on default device
	return uc.playbackPort.Play(uri, "")
}
