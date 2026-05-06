// AuthPort defines authentication operations
package ports

type AuthPort interface {
	Login() (string, error)
	Logout() error
	GetAccessToken() (string, error)
	RefreshToken() error
}
