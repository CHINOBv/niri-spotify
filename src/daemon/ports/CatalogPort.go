// CatalogPort defines catalog search operations
package ports

import "niri-spotify-daemon/domain"

type CatalogPort interface {
	Search(query string, types []string, limit int, offset int) (*domain.SearchResult, error)
}
