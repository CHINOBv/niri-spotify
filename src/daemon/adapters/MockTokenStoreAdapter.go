// MockTokenStoreAdapter implements TokenStorePort for testing
package adapters

import (
	"niri-spotify-daemon/domain"
)

type MockTokenStoreAdapter struct {
	token *domain.Token
}

func NewMockTokenStoreAdapter() *MockTokenStoreAdapter {
	return &MockTokenStoreAdapter{}
}

func (m *MockTokenStoreAdapter) Save(token *domain.Token) error {
	m.token = token
	return nil
}

func (m *MockTokenStoreAdapter) Load() (*domain.Token, error) {
	if m.token == nil {
		return nil, nil
	}
	return m.token, nil
}

func (m *MockTokenStoreAdapter) Clear() error {
	m.token = nil
	return nil
}
