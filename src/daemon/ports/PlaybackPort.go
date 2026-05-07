// PlaybackPort defines playback control operations
package ports

type PlaybackPort interface {
	Play(uri string, deviceID string) error
	Resume() error
	Pause() error
	Seek(positionMs int) error
	Next() error
	Prev() error
	SetVolume(volume float64) error
}
