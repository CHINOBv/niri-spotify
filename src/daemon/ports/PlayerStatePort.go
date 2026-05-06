// PlayerStatePort defines player state operations
package ports

import "niri-spotify-daemon/domain"

type PlayerStatePort interface {
	CurrentState() (*domain.PlayerState, error)
	Subscribe(handler func(*domain.PlayerState)) func()
}
