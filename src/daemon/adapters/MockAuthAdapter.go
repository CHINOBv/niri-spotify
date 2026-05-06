// MockAuthAdapter implements AuthPort for testing
package adapters

type MockAuthAdapter struct {
	accessToken string
}

func NewMockAuthAdapter() *MockAuthAdapter {
	return &MockAuthAdapter{accessToken: "mock-access-token"}
}

func (m *MockAuthAdapter) Login() (string, error) {
	m.accessToken = "mock-access-token-after-login"
	return "http://localhost:8080/mock-login", nil
}

func (m *MockAuthAdapter) Logout() error {
	m.accessToken = ""
	return nil
}

func (m *MockAuthAdapter) GetAccessToken() (string, error) {
	if m.accessToken == "" {
		return "", nil
	}
	return m.accessToken, nil
}

func (m *MockAuthAdapter) RefreshToken() error {
	m.accessToken = "mock-refresh-token"
	return nil
}
