package services

import (
	"context"
	"fmt"
	"strings"

	"wilayahid/internal/domain"
	"wilayahid/internal/drivers"
)

type EntityType string

const (
	EntityProvince EntityType = "province"
	EntityRegency  EntityType = "regency"
	EntityDistrict EntityType = "district"
	EntityVillage  EntityType = "village"
)

type TreeNode struct {
	ID       string     `json:"id"`
	Type     string     `json:"type"`
	Code     string     `json:"code"`
	Name     string     `json:"name"`
	Children []TreeNode `json:"children,omitempty"`
}

type AncestorItem struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type AncestorChain struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	Code      string         `json:"code"`
	Name      string         `json:"name"`
	Ancestors []AncestorItem `json:"ancestors"`
}

type Service struct {
	driver drivers.Driver
}

func New(driver drivers.Driver) *Service {
	return &Service{driver: driver}
}

func (s *Service) Provinces(ctx context.Context) ([]domain.Province, error) {
	return s.driver.Provinces(ctx)
}

func (s *Service) Regencies(ctx context.Context, provinceID string) ([]domain.Regency, error) {
	return s.driver.Regencies(ctx, provinceID)
}

func (s *Service) Districts(ctx context.Context, regencyID string) ([]domain.District, error) {
	return s.driver.Districts(ctx, regencyID)
}

func (s *Service) Villages(ctx context.Context, districtID string) ([]domain.Village, error) {
	return s.driver.Villages(ctx, districtID)
}

func (s *Service) Version(ctx context.Context) (domain.Metadata, error) {
	return s.driver.Version(ctx)
}

func (s *Service) Search(ctx context.Context, query string, opts drivers.SearchOptions) ([]drivers.SearchResult, error) {
	return s.driver.Search(ctx, query, opts)
}

func (s *Service) Tree(ctx context.Context, id string, depth int) ([]TreeNode, error) {
	if depth <= 0 {
		depth = 1
	}

	if id == "" {
		provinces, err := s.driver.Provinces(ctx)
		if err != nil {
			return nil, err
		}

		nodes := make([]TreeNode, 0, len(provinces))
		for _, p := range provinces {
			node := TreeNode{
				ID:   p.ID,
				Type: string(EntityProvince),
				Code: p.Code,
				Name: p.Name,
			}
			if depth > 1 {
				children, err := s.buildProvinceChildren(ctx, p, depth-1)
				if err != nil {
					return nil, err
				}
				node.Children = children
			}
			nodes = append(nodes, node)
		}
		return nodes, nil
	}

	entityType, err := InferEntityType(id)
	if err != nil {
		return nil, err
	}

	node, err := s.buildNode(ctx, id, entityType, depth)
	if err != nil {
		return nil, err
	}
	return []TreeNode{node}, nil
}

func (s *Service) Ancestors(ctx context.Context, id string) (*AncestorChain, error) {
	entityType, err := InferEntityType(id)
	if err != nil {
		return nil, err
	}

	switch entityType {
	case EntityProvince:
		provinces, err := s.driver.Provinces(ctx)
		if err != nil {
			return nil, err
		}
		for _, p := range provinces {
			if p.ID == id {
				return &AncestorChain{
					ID:        p.ID,
					Type:      string(EntityProvince),
					Code:      p.Code,
					Name:      p.Name,
					Ancestors: []AncestorItem{},
				}, nil
			}
		}
		return nil, fmt.Errorf("province not found: %s", id)

	case EntityRegency:
		regency, ancestors, err := s.findRegency(ctx, id)
		if err != nil {
			return nil, err
		}
		return &AncestorChain{
			ID:        regency.ID,
			Type:      string(EntityRegency),
			Code:      regency.Code,
			Name:      regency.Name,
			Ancestors: ancestors,
		}, nil

	case EntityDistrict:
		district, ancestors, err := s.findDistrict(ctx, id)
		if err != nil {
			return nil, err
		}
		return &AncestorChain{
			ID:        district.ID,
			Type:      string(EntityDistrict),
			Code:      district.Code,
			Name:      district.Name,
			Ancestors: ancestors,
		}, nil

	case EntityVillage:
		village, ancestors, err := s.findVillage(ctx, id)
		if err != nil {
			return nil, err
		}
		return &AncestorChain{
			ID:        village.ID,
			Type:      string(EntityVillage),
			Code:      village.Code,
			Name:      village.Name,
			Ancestors: ancestors,
		}, nil

	default:
		return nil, fmt.Errorf("unsupported entity type")
	}
}

func InferEntityType(id string) (EntityType, error) {
	id = strings.TrimSpace(id)
	switch len(id) {
	case 2:
		return EntityProvince, nil
	case 4:
		return EntityRegency, nil
	case 6:
		return EntityDistrict, nil
	case 10:
		return EntityVillage, nil
	default:
		return "", fmt.Errorf("invalid wilayah id: %s", id)
	}
}

func (s *Service) buildNode(ctx context.Context, id string, entityType EntityType, depth int) (TreeNode, error) {
	switch entityType {
	case EntityProvince:
		provinces, err := s.driver.Provinces(ctx)
		if err != nil {
			return TreeNode{}, err
		}
		for _, p := range provinces {
			if p.ID != id {
				continue
			}
			node := TreeNode{
				ID:   p.ID,
				Type: string(EntityProvince),
				Code: p.Code,
				Name: p.Name,
			}
			if depth > 1 {
				children, err := s.buildProvinceChildren(ctx, p, depth-1)
				if err != nil {
					return TreeNode{}, err
				}
				node.Children = children
			}
			return node, nil
		}
		return TreeNode{}, fmt.Errorf("province not found: %s", id)

	case EntityRegency:
		regency, _, err := s.findRegency(ctx, id)
		if err != nil {
			return TreeNode{}, err
		}
		node := TreeNode{
			ID:   regency.ID,
			Type: string(EntityRegency),
			Code: regency.Code,
			Name: regency.Name,
		}
		if depth > 1 {
			children, err := s.buildRegencyChildren(ctx, regency, depth-1)
			if err != nil {
				return TreeNode{}, err
			}
			node.Children = children
		}
		return node, nil

	case EntityDistrict:
		district, _, err := s.findDistrict(ctx, id)
		if err != nil {
			return TreeNode{}, err
		}
		node := TreeNode{
			ID:   district.ID,
			Type: string(EntityDistrict),
			Code: district.Code,
			Name: district.Name,
		}
		if depth > 1 {
			children, err := s.buildDistrictChildren(ctx, district, depth-1)
			if err != nil {
				return TreeNode{}, err
			}
			node.Children = children
		}
		return node, nil

	case EntityVillage:
		village, _, err := s.findVillage(ctx, id)
		if err != nil {
			return TreeNode{}, err
		}
		return TreeNode{
			ID:   village.ID,
			Type: string(EntityVillage),
			Code: village.Code,
			Name: village.Name,
		}, nil

	default:
		return TreeNode{}, fmt.Errorf("unsupported entity type")
	}
}

func (s *Service) buildProvinceChildren(ctx context.Context, province domain.Province, depth int) ([]TreeNode, error) {
	regencies, err := s.driver.Regencies(ctx, province.ID)
	if err != nil {
		return nil, err
	}

	children := make([]TreeNode, 0, len(regencies))
	for _, r := range regencies {
		node := TreeNode{
			ID:   r.ID,
			Type: string(EntityRegency),
			Code: r.Code,
			Name: r.Name,
		}
		if depth > 1 {
			sub, err := s.buildRegencyChildren(ctx, r, depth-1)
			if err != nil {
				return nil, err
			}
			node.Children = sub
		}
		children = append(children, node)
	}
	return children, nil
}

func (s *Service) buildRegencyChildren(ctx context.Context, regency domain.Regency, depth int) ([]TreeNode, error) {
	districts, err := s.driver.Districts(ctx, regency.ID)
	if err != nil {
		return nil, err
	}

	children := make([]TreeNode, 0, len(districts))
	for _, d := range districts {
		node := TreeNode{
			ID:   d.ID,
			Type: string(EntityDistrict),
			Code: d.Code,
			Name: d.Name,
		}
		if depth > 1 {
			sub, err := s.buildDistrictChildren(ctx, d, depth-1)
			if err != nil {
				return nil, err
			}
			node.Children = sub
		}
		children = append(children, node)
	}
	return children, nil
}

func (s *Service) buildDistrictChildren(ctx context.Context, district domain.District, depth int) ([]TreeNode, error) {
	if depth <= 0 {
		return nil, nil
	}

	villages, err := s.driver.Villages(ctx, district.ID)
	if err != nil {
		return nil, err
	}

	children := make([]TreeNode, 0, len(villages))
	for _, v := range villages {
		children = append(children, TreeNode{
			ID:   v.ID,
			Type: string(EntityVillage),
			Code: v.Code,
			Name: v.Name,
		})
	}
	return children, nil
}

func (s *Service) findRegency(ctx context.Context, id string) (domain.Regency, []AncestorItem, error) {
	provinces, err := s.driver.Provinces(ctx)
	if err != nil {
		return domain.Regency{}, nil, err
	}

	for _, p := range provinces {
		regencies, err := s.driver.Regencies(ctx, p.ID)
		if err != nil {
			return domain.Regency{}, nil, err
		}
		for _, r := range regencies {
			if r.ID == id {
				return r, []AncestorItem{{
					Type: string(EntityProvince),
					ID:   p.ID,
					Code: p.Code,
					Name: p.Name,
				}}, nil
			}
		}
	}

	return domain.Regency{}, nil, fmt.Errorf("regency not found: %s", id)
}

func (s *Service) findDistrict(ctx context.Context, id string) (domain.District, []AncestorItem, error) {
	provinces, err := s.driver.Provinces(ctx)
	if err != nil {
		return domain.District{}, nil, err
	}

	for _, p := range provinces {
		regencies, err := s.driver.Regencies(ctx, p.ID)
		if err != nil {
			return domain.District{}, nil, err
		}
		for _, r := range regencies {
			districts, err := s.driver.Districts(ctx, r.ID)
			if err != nil {
				return domain.District{}, nil, err
			}
			for _, d := range districts {
				if d.ID == id {
					return d, []AncestorItem{
						{Type: string(EntityProvince), ID: p.ID, Code: p.Code, Name: p.Name},
						{Type: string(EntityRegency), ID: r.ID, Code: r.Code, Name: r.Name},
					}, nil
				}
			}
		}
	}

	return domain.District{}, nil, fmt.Errorf("district not found: %s", id)
}

func (s *Service) findVillage(ctx context.Context, id string) (domain.Village, []AncestorItem, error) {
	provinces, err := s.driver.Provinces(ctx)
	if err != nil {
		return domain.Village{}, nil, err
	}

	for _, p := range provinces {
		regencies, err := s.driver.Regencies(ctx, p.ID)
		if err != nil {
			return domain.Village{}, nil, err
		}
		for _, r := range regencies {
			districts, err := s.driver.Districts(ctx, r.ID)
			if err != nil {
				return domain.Village{}, nil, err
			}
			for _, d := range districts {
				villages, err := s.driver.Villages(ctx, d.ID)
				if err != nil {
					return domain.Village{}, nil, err
				}
				for _, v := range villages {
					if v.ID == id {
						return v, []AncestorItem{
							{Type: string(EntityProvince), ID: p.ID, Code: p.Code, Name: p.Name},
							{Type: string(EntityRegency), ID: r.ID, Code: r.Code, Name: r.Name},
							{Type: string(EntityDistrict), ID: d.ID, Code: d.Code, Name: d.Name},
						}, nil
					}
				}
			}
		}
	}

	return domain.Village{}, nil, fmt.Errorf("village not found: %s", id)
}
