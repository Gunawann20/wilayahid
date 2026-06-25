package search_test

import (
	"testing"

	"wilayahid/internal/domain"
	"wilayahid/internal/drivers"
	"wilayahid/internal/search"
)

func TestSearchByAliasAndCode(t *testing.T) {
	engine := search.NewInMemoryEngine(
		[]domain.Province{{ID: "32", Code: "32", Name: "Jawa Barat", Aliases: []string{"Jabar"}, IsActive: true}},
		[]domain.Regency{{ID: "3201", ProvinceID: "32", Code: "3201", Name: "Kabupaten Bogor", IsActive: true}},
		[]domain.District{},
		[]domain.Village{},
	)

	aliasResults := engine.Search("jabar", drivers.SearchOptions{Limit: 10})
	if len(aliasResults) != 1 || aliasResults[0].Type != "province" {
		t.Fatalf("expected province alias match, got %+v", aliasResults)
	}

	codeResults := engine.Search("3201", drivers.SearchOptions{Limit: 10})
	if len(codeResults) != 1 || codeResults[0].Type != "regency" {
		t.Fatalf("expected regency code match, got %+v", codeResults)
	}
}
