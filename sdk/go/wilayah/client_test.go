package wilayah_test

import (
	"context"
	"testing"

	"wilayahid/sdk/go/wilayah"
)

func TestSDKJSONMode(t *testing.T) {
	client, err := wilayah.New(wilayah.WithJSONDriver("../../../internal/validator/testdata"))
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	provinces, err := client.Provinces(context.Background())
	if err != nil || len(provinces) != 1 {
		t.Fatalf("provinces: %v len=%d", err, len(provinces))
	}

	results, err := client.Search(context.Background(), "bogor", wilayah.SearchOptions{Limit: 5})
	if err != nil || len(results) != 1 {
		t.Fatalf("search: %v %+v", err, results)
	}
}
