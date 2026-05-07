// RefreshToken use case
package usecases

import "niri-spotify-daemon/ports"

type RefreshTokenUseCase struct {
	authPort       ports.AuthPort
	tokenStorePort ports.TokenStorePort
}

func NewRefreshTokenUseCase(authPort ports.AuthPort, tokenStorePort ports.TokenStorePort) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{
		authPort:       authPort,
		tokenStorePort: tokenStorePort,
	}
}

func (uc *RefreshTokenUseCase) Execute() error {
	return uc.authPort.RefreshToken()
}
