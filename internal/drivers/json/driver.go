package jsondriver

import (
	"context"
	"fmt"

	"wilayahid/internal/dataset"
	"wilayahid/internal/domain"
	"wilayahid/internal/drivers"
	"wilayahid/internal/search"
)

type Driver struct {
	data *dataset.Dataset
}

func New(path string) (*Driver, error) {
	data, err := dataset.Load(path)
	if err != nil {
		return nil, err
	}
	return &Driver{data: data}, nil
}

func NewFromDataset(data *dataset.Dataset) *Driver {
	return &Driver{data: data}
}

func (d *Driver) Provinces(ctx context.Context) ([]domain.Province, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return d.data.Provinces(), nil
}

func (d *Driver) Regencies(ctx context.Context, provinceID string) ([]domain.Regency, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var result []domain.Regency
	for _, r := range d.data.Regencies() {
		if r.ProvinceID == provinceID {
			result = append(result, r)
		}
	}
	return result, nil
}

func (d *Driver) Districts(ctx context.Context, regencyID string) ([]domain.District, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var result []domain.District
	for _, dist := range d.data.Districts() {
		if dist.RegencyID == regencyID {
			result = append(result, dist)
		}
	}
	return result, nil
}

func (d *Driver) Villages(ctx context.Context, districtID string) ([]domain.Village, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	district, ok := d.findDistrict(districtID)
	if !ok {
		return nil, fmt.Errorf("district not found: %s", districtID)
	}

	regency, ok := d.findRegency(district.RegencyID)
	if !ok {
		return nil, fmt.Errorf("regency not found: %s", district.RegencyID)
	}

	province, ok := d.findProvince(regency.ProvinceID)
	if !ok {
		return nil, fmt.Errorf("province not found: %s", regency.ProvinceID)
	}

	villages, err := d.data.VillagesForProvince(province.Code)
	if err != nil {
		return nil, err
	}

	var result []domain.Village
	for _, v := range villages {
		if v.DistrictID == districtID {
			result = append(result, v)
		}
	}
	return result, nil
}

func (d *Driver) Version(ctx context.Context) (domain.Metadata, error) {
	if err := ctx.Err(); err != nil {
		return domain.Metadata{}, err
	}
	return d.data.Metadata(), nil
}

func (d *Driver) Search(ctx context.Context, query string, opts drivers.SearchOptions) ([]drivers.SearchResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	villages, err := d.data.AllVillages()
	if err != nil {
		return nil, err
	}

	engine := search.NewInMemoryEngine(
		d.data.Provinces(),
		d.data.Regencies(),
		d.data.Districts(),
		villages,
	)

	return engine.Search(query, opts), nil
}

func (d *Driver) findProvince(id string) (domain.Province, bool) {
	for _, p := range d.data.Provinces() {
		if p.ID == id {
			return p, true
		}
	}
	return domain.Province{}, false
}

func (d *Driver) findRegency(id string) (domain.Regency, bool) {
	for _, r := range d.data.Regencies() {
		if r.ID == id {
			return r, true
		}
	}
	return domain.Regency{}, false
}

func (d *Driver) findDistrict(id string) (domain.District, bool) {
	for _, dist := range d.data.Districts() {
		if dist.ID == id {
			return dist, true
		}
	}
	return domain.District{}, false
}
