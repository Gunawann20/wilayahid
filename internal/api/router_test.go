package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"wilayahid/internal/api"
	"wilayahid/internal/config"
	jsondriver "wilayahid/internal/drivers/json"
	"wilayahid/internal/services"
)

func TestAPIEndpoints(t *testing.T) {
	driver, err := jsondriver.New("../validator/testdata")
	if err != nil {
		t.Fatalf("driver: %v", err)
	}

	cfg := &config.Config{
		API: config.APIConfig{RateLimit: 0},
	}
	service := services.New(driver)
	app := api.NewRouter(cfg, service)

	t.Run("provinces", func(t *testing.T) {
		resp := request(t, app, http.MethodGet, "/v1/provinces")
		assertStatus(t, resp, http.StatusOK)
	})

	t.Run("regencies", func(t *testing.T) {
		resp := request(t, app, http.MethodGet, "/v1/provinces/32/regencies")
		assertStatus(t, resp, http.StatusOK)
	})

	t.Run("search", func(t *testing.T) {
		resp := request(t, app, http.MethodGet, "/v1/search?q=jabar")
		assertStatus(t, resp, http.StatusOK)
	})

	t.Run("tree", func(t *testing.T) {
		resp := request(t, app, http.MethodGet, "/v1/tree?id=32&depth=3")
		assertStatus(t, resp, http.StatusOK)

		var nodes []map[string]any
		if err := json.Unmarshal(respBody(resp), &nodes); err != nil {
			t.Fatal(err)
		}
		if len(nodes) != 1 {
			t.Fatalf("expected 1 root node, got %d", len(nodes))
		}
	})

	t.Run("ancestors", func(t *testing.T) {
		resp := request(t, app, http.MethodGet, "/v1/ancestors?id=3201011001")
		assertStatus(t, resp, http.StatusOK)
	})

	t.Run("openapi", func(t *testing.T) {
		resp := request(t, app, http.MethodGet, "/v1/openapi.json")
		assertStatus(t, resp, http.StatusOK)
	})
}

func request(t *testing.T, app interface {
	Test(req *http.Request, msTimeout ...int) (*http.Response, error)
}, method, target string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, target, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func assertStatus(t *testing.T, resp *http.Response, want int) {
	t.Helper()
	if resp.StatusCode != want {
		t.Fatalf("status=%d body=%s", resp.StatusCode, string(respBody(resp)))
	}
}

func respBody(resp *http.Response) []byte {
	data, _ := io.ReadAll(resp.Body)
	return data
}
