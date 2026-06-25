package drivers

import (
	"context"

	"wilayahid/internal/domain"
)

type SearchOptions struct {
	Limit  int
	Offset int
}

type SearchResult struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
	Path string `json:"path"`
}

type Driver interface {
	Provinces(ctx context.Context) ([]domain.Province, error)
	Regencies(ctx context.Context, provinceID string) ([]domain.Regency, error)
	Districts(ctx context.Context, regencyID string) ([]domain.District, error)
	Villages(ctx context.Context, districtID string) ([]domain.Village, error)
	Version(ctx context.Context) (domain.Metadata, error)
	Search(ctx context.Context, query string, opts SearchOptions) ([]SearchResult, error)
}
