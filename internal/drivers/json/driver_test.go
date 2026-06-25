package jsondriver_test

import (
	"context"
	"testing"

	"wilayahid/internal/drivers"
	jsondriver "wilayahid/internal/drivers/json"
)

func TestJSONDriverHierarchy(t *testing.T) {
	driver, err := jsondriver.New("../../validator/testdata")
	if err != nil {
		t.Fatalf("create driver: %v", err)
	}

	provinces, err := driver.Provinces(context.Background())
	if err != nil || len(provinces) != 1 {
		t.Fatalf("provinces: %v %d", err, len(provinces))
	}

	regencies, err := driver.Regencies(context.Background(), "32")
	if err != nil || len(regencies) != 1 {
		t.Fatalf("regencies: %v %d", err, len(regencies))
	}

	districts, err := driver.Districts(context.Background(), "3201")
	if err != nil || len(districts) != 1 {
		t.Fatalf("districts: %v %d", err, len(districts))
	}

	villages, err := driver.Villages(context.Background(), "320101")
	if err != nil || len(villages) != 1 {
		t.Fatalf("villages: %v %d", err, len(villages))
	}

	results, err := driver.Search(context.Background(), "jabar", drivers.SearchOptions{Limit: 10})
	if err != nil || len(results) != 1 {
		t.Fatalf("search: %v %+v", err, results)
	}
}
