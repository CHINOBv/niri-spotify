// Secret Service adapter for secure token storage
package adapters

import (
	"fmt"

	"github.com/99designs/keyring"
	"niri-spotify-daemon/domain"
)

type SecretServiceAdapter struct {
	keyring     keyring.Keyring
	serviceName string
}

func NewSecretServiceAdapter(serviceName string) (*SecretServiceAdapter, error) {
	kr, err := keyring.Open(keyring.Config{
		ServiceName: serviceName,
		AllowedBackends: []keyring.BackendType{
			keyring.SecretServiceBackend,
			keyring.KWalletBackend,
			keyring.KeychainBackend,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open keyring: %w", err)
	}

	return &SecretServiceAdapter{
		keyring:     kr,
		serviceName: serviceName,
	}, nil
}

func (a *SecretServiceAdapter) Save(token *domain.Token) error {
	// Store access token
	if err := a.keyring.Set(keyring.Item{
		Key:         "access_token",
		Data:        []byte(token.AccessToken),
		Description: "Spotify access token",
	}); err != nil {
		return fmt.Errorf("failed to save access token: %w", err)
	}

	// Store refresh token
	if err := a.keyring.Set(keyring.Item{
		Key:         "refresh_token",
		Data:        []byte(token.RefreshToken),
		Description: "Spotify refresh token",
	}); err != nil {
		return fmt.Errorf("failed to save refresh token: %w", err)
	}

	// Store expiration
	if err := a.keyring.Set(keyring.Item{
		Key:         "expires_at",
		Data:        []byte(fmt.Sprintf("%d", token.ExpiresAt)),
		Description: "Spotify token expiration",
	}); err != nil {
		return fmt.Errorf("failed to save expiration: %w", err)
	}

	return nil
}

func (a *SecretServiceAdapter) Load() (*domain.Token, error) {
	// Load access token
	accessTokenItem, err := a.keyring.Get("access_token")
	if err != nil {
		return nil, fmt.Errorf("failed to load access token: %w", err)
	}

	// Load refresh token
	refreshTokenItem, err := a.keyring.Get("refresh_token")
	if err != nil {
		return nil, fmt.Errorf("failed to load refresh token: %w", err)
	}

	// Load expiration
	expiresAtItem, err := a.keyring.Get("expires_at")
	if err != nil {
		return nil, fmt.Errorf("failed to load expiration: %w", err)
	}

	var expiresAt int64
	if _, err := fmt.Sscanf(string(expiresAtItem.Data), "%d", &expiresAt); err != nil {
		return nil, fmt.Errorf("failed to parse expiration: %w", err)
	}

	return &domain.Token{
		AccessToken:  string(accessTokenItem.Data),
		RefreshToken: string(refreshTokenItem.Data),
		ExpiresAt:    expiresAt,
		TokenType:    "Bearer",
	}, nil
}

func (a *SecretServiceAdapter) Clear() error {
	// Clear access token
	if err := a.keyring.Remove("access_token"); err != nil && err != keyring.ErrKeyNotFound {
		return fmt.Errorf("failed to clear access token: %w", err)
	}

	// Clear refresh token
	if err := a.keyring.Remove("refresh_token"); err != nil && err != keyring.ErrKeyNotFound {
		return fmt.Errorf("failed to clear refresh token: %w", err)
	}

	// Clear expiration
	if err := a.keyring.Remove("expires_at"); err != nil && err != keyring.ErrKeyNotFound {
		return fmt.Errorf("failed to clear expiration: %w", err)
	}

	return nil
}
