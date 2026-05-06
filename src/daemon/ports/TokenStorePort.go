// TokenStorePort defines token storage operations
package ports

import "niri-spotify-daemon/domain"

type TokenStorePort interface {
	Save(token *domain.Token) error
	Load() (*domain.Token, error)
	Clear() error
}
