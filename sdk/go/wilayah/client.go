package wilayah

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	apidriver "wilayahid/internal/drivers/api"
	"wilayahid/internal/domain"
	"wilayahid/internal/drivers"
	databasedriver "wilayahid/internal/drivers/database"
	jsondriver "wilayahid/internal/drivers/json"
	"wilayahid/internal/services"
)

type Client struct {
	driver drivers.Driver
}

type Option func(*Client) error

func New(opts ...Option) (*Client, error) {
	client := &Client{}
	for _, opt := range opts {
		if err := opt(client); err != nil {
			return nil, err
		}
	}
	if client.driver == nil {
		return nil, fmt.Errorf("no driver configured")
	}
	return client, nil
}

func WithJSONDriver(path string) Option {
	return func(c *Client) error {
		driver, err := jsondriver.New(path)
		if err != nil {
			return err
		}
		c.driver = driver
		return nil
	}
}

func WithPostgres(dsn string) Option {
	return func(c *Client) error {
		driver, err := databasedriver.Open(dsn)
		if err != nil {
			return err
		}
		c.driver = driver
		return nil
	}
}

func WithAPI(baseURL string) Option {
	return func(c *Client) error {
		driver, err := apidriver.New(baseURL)
		if err != nil {
			return err
		}
		c.driver = driver
		return nil
	}
}

func WithGormDB(db *gorm.DB) Option {
	return func(c *Client) error {
		c.driver = databasedriver.New(db)
		return nil
	}
}

func WithDriver(driver drivers.Driver) Option {
	return func(c *Client) error {
		c.driver = driver
		return nil
	}
}

func (c *Client) service() *services.Service {
	return services.New(c.driver)
}

func (c *Client) Provinces(ctx context.Context) ([]domain.Province, error) {
	return c.driver.Provinces(ctx)
}

func (c *Client) Regencies(ctx context.Context, provinceID string) ([]domain.Regency, error) {
	return c.driver.Regencies(ctx, provinceID)
}

func (c *Client) Districts(ctx context.Context, regencyID string) ([]domain.District, error) {
	return c.driver.Districts(ctx, regencyID)
}

func (c *Client) Villages(ctx context.Context, districtID string) ([]domain.Village, error) {
	return c.driver.Villages(ctx, districtID)
}

func (c *Client) Version(ctx context.Context) (domain.Metadata, error) {
	return c.driver.Version(ctx)
}

func (c *Client) Search(ctx context.Context, query string, opts drivers.SearchOptions) ([]drivers.SearchResult, error) {
	return c.driver.Search(ctx, query, opts)
}

func (c *Client) Tree(ctx context.Context, id string, depth int) ([]TreeNode, error) {
	nodes, err := c.service().Tree(ctx, id, depth)
	if err != nil {
		return nil, err
	}
	return toTreeNodes(nodes), nil
}

func (c *Client) Ancestors(ctx context.Context, id string) (*AncestorChain, error) {
	chain, err := c.service().Ancestors(ctx, id)
	if err != nil {
		return nil, err
	}
	return toAncestorChain(chain), nil
}

func toTreeNodes(nodes []services.TreeNode) []TreeNode {
	result := make([]TreeNode, len(nodes))
	for i, n := range nodes {
		result[i] = TreeNode{
			ID:       n.ID,
			Type:     n.Type,
			Code:     n.Code,
			Name:     n.Name,
			Children: toTreeNodes(n.Children),
		}
	}
	return result
}

func toAncestorChain(chain *services.AncestorChain) *AncestorChain {
	if chain == nil {
		return nil
	}
	ancestors := make([]AncestorItem, len(chain.Ancestors))
	for i, a := range chain.Ancestors {
		ancestors[i] = AncestorItem{
			Type: a.Type,
			ID:   a.ID,
			Code: a.Code,
			Name: a.Name,
		}
	}
	return &AncestorChain{
		ID:        chain.ID,
		Type:      chain.Type,
		Code:      chain.Code,
		Name:      chain.Name,
		Ancestors: ancestors,
	}
}
