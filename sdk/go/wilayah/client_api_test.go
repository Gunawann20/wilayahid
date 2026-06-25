package wilayah_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2/middleware/adaptor"

	"wilayahid/internal/api"
	"wilayahid/internal/config"
	jsondriver "wilayahid/internal/drivers/json"
	"wilayahid/internal/services"
	"wilayahid/sdk/go/wilayah"
)

func TestSDKAPIMode(t *testing.T) {
	driver, err := jsondriver.New("../../../internal/validator/testdata")
	if err != nil {
		t.Fatalf("driver: %v", err)
	}

	cfg := &config.Config{API: config.APIConfig{RateLimit: 0}}
	app := api.NewRouter(cfg, services.New(driver))
	server := httptest.NewServer(adaptor.FiberApp(app))
	defer server.Close()

	client, err := wilayah.New(wilayah.WithAPI(server.URL + "/v1"))
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	provinces, err := client.Provinces(context.Background())
	if err != nil || len(provinces) != 1 {
		t.Fatalf("provinces: %v len=%d", err, len(provinces))
	}

	tree, err := client.Tree(context.Background(), "32", 2)
	if err != nil || len(tree) != 1 {
		t.Fatalf("tree: %v %+v", err, tree)
	}

	ancestors, err := client.Ancestors(context.Background(), "3201011001")
	if err != nil || ancestors.Type != "village" {
		t.Fatalf("ancestors: %v %+v", err, ancestors)
	}
}
