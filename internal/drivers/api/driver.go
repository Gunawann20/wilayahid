package apidriver

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"wilayahid/internal/domain"
	"wilayahid/internal/drivers"
	"wilayahid/internal/services"
)

type Driver struct {
	baseURL    string
	httpClient *http.Client
}

func New(baseURL string) (*Driver, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("baseURL is required")
	}
	return &Driver{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

func (d *Driver) Provinces(ctx context.Context) ([]domain.Province, error) {
	var result []domain.Province
	if err := d.getJSON(ctx, "/provinces", &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (d *Driver) Regencies(ctx context.Context, provinceID string) ([]domain.Regency, error) {
	var result []domain.Regency
	if err := d.getJSON(ctx, "/provinces/"+url.PathEscape(provinceID)+"/regencies", &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (d *Driver) Districts(ctx context.Context, regencyID string) ([]domain.District, error) {
	var result []domain.District
	if err := d.getJSON(ctx, "/regencies/"+url.PathEscape(regencyID)+"/districts", &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (d *Driver) Villages(ctx context.Context, districtID string) ([]domain.Village, error) {
	var result []domain.Village
	if err := d.getJSON(ctx, "/districts/"+url.PathEscape(districtID)+"/villages", &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (d *Driver) Version(ctx context.Context) (domain.Metadata, error) {
	var result domain.Metadata
	if err := d.getJSON(ctx, "/version", &result); err != nil {
		return domain.Metadata{}, err
	}
	return result, nil
}

func (d *Driver) Search(ctx context.Context, query string, opts drivers.SearchOptions) ([]drivers.SearchResult, error) {
	params := url.Values{}
	params.Set("q", query)
	if opts.Limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.Offset > 0 {
		params.Set("offset", fmt.Sprintf("%d", opts.Offset))
	}

	var result []drivers.SearchResult
	if err := d.getJSON(ctx, "/search?"+params.Encode(), &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (d *Driver) Tree(ctx context.Context, id string, depth int) ([]services.TreeNode, error) {
	params := url.Values{}
	if id != "" {
		params.Set("id", id)
	}
	if depth > 0 {
		params.Set("depth", fmt.Sprintf("%d", depth))
	}

	path := "/tree"
	if encoded := params.Encode(); encoded != "" {
		path += "?" + encoded
	}

	var result []services.TreeNode
	if err := d.getJSON(ctx, path, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (d *Driver) Ancestors(ctx context.Context, id string) (*services.AncestorChain, error) {
	params := url.Values{}
	params.Set("id", id)

	var result services.AncestorChain
	if err := d.getJSON(ctx, "/ancestors?"+params.Encode(), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (d *Driver) getJSON(ctx context.Context, path string, dest any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.baseURL+path, nil)
	if err != nil {
		return err
	}

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode >= 400 {
		var errResp struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(body, &errResp) == nil && errResp.Error.Message != "" {
			return fmt.Errorf("%s: %s", errResp.Error.Code, errResp.Error.Message)
		}
		return fmt.Errorf("api request failed: status %d", resp.StatusCode)
	}

	if err := json.Unmarshal(body, dest); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}
