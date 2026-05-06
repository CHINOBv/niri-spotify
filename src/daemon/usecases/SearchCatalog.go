// SearchCatalog use case
package usecases

import (
	"niri-spotify-daemon/domain"
	"niri-spotify-daemon/ports"
)

type SearchCatalogUseCase struct {
	catalogPort ports.CatalogPort
}

func NewSearchCatalogUseCase(catalogPort ports.CatalogPort) *SearchCatalogUseCase {
	return &SearchCatalogUseCase{catalogPort: catalogPort}
}

func (uc *SearchCatalogUseCase) Execute(query string) (*domain.SearchResult, error) {
	// Default search types: tracks, albums, artists
	// For now, we'll just search tracks
	return uc.catalogPort.Search(query, []string{"track"}, 10, 0)
}
