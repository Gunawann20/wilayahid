package cache

import (
	"context"
	"time"

	"wilayahid/internal/domain"
	"wilayahid/internal/drivers"
)

type CachedDriver struct {
	inner drivers.Driver
	cache Cache
	ttl   time.Duration
}

func WrapDriver(inner drivers.Driver, cache Cache, ttl time.Duration) drivers.Driver {
	if cache == nil {
		cache = NewNull()
	}
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return &CachedDriver{inner: inner, cache: cache, ttl: ttl}
}

func (d *CachedDriver) Provinces(ctx context.Context) ([]domain.Province, error) {
	key := KeyProvinces()
	var cached []domain.Province
	if ok, err := d.cache.Get(ctx, key, &cached); err != nil {
		return nil, err
	} else if ok {
		return cached, nil
	}

	result, err := d.inner.Provinces(ctx)
	if err != nil {
		return nil, err
	}
	_ = d.cache.Set(ctx, key, result, d.ttl)
	return result, nil
}

func (d *CachedDriver) Regencies(ctx context.Context, provinceID string) ([]domain.Regency, error) {
	key := KeyRegencies(provinceID)
	var cached []domain.Regency
	if ok, err := d.cache.Get(ctx, key, &cached); err != nil {
		return nil, err
	} else if ok {
		return cached, nil
	}

	result, err := d.inner.Regencies(ctx, provinceID)
	if err != nil {
		return nil, err
	}
	_ = d.cache.Set(ctx, key, result, d.ttl)
	return result, nil
}

func (d *CachedDriver) Districts(ctx context.Context, regencyID string) ([]domain.District, error) {
	key := KeyDistricts(regencyID)
	var cached []domain.District
	if ok, err := d.cache.Get(ctx, key, &cached); err != nil {
		return nil, err
	} else if ok {
		return cached, nil
	}

	result, err := d.inner.Districts(ctx, regencyID)
	if err != nil {
		return nil, err
	}
	_ = d.cache.Set(ctx, key, result, d.ttl)
	return result, nil
}

func (d *CachedDriver) Villages(ctx context.Context, districtID string) ([]domain.Village, error) {
	key := KeyVillages(districtID)
	var cached []domain.Village
	if ok, err := d.cache.Get(ctx, key, &cached); err != nil {
		return nil, err
	} else if ok {
		return cached, nil
	}

	result, err := d.inner.Villages(ctx, districtID)
	if err != nil {
		return nil, err
	}
	_ = d.cache.Set(ctx, key, result, d.ttl)
	return result, nil
}

func (d *CachedDriver) Version(ctx context.Context) (domain.Metadata, error) {
	key := KeyVersion()
	var cached domain.Metadata
	if ok, err := d.cache.Get(ctx, key, &cached); err != nil {
		return domain.Metadata{}, err
	} else if ok {
		return cached, nil
	}

	result, err := d.inner.Version(ctx)
	if err != nil {
		return domain.Metadata{}, err
	}
	_ = d.cache.Set(ctx, key, result, d.ttl)
	return result, nil
}

func (d *CachedDriver) Search(ctx context.Context, query string, opts drivers.SearchOptions) ([]drivers.SearchResult, error) {
	key := KeySearch(query, opts.Limit, opts.Offset)
	var cached []drivers.SearchResult
	if ok, err := d.cache.Get(ctx, key, &cached); err != nil {
		return nil, err
	} else if ok {
		return cached, nil
	}

	result, err := d.inner.Search(ctx, query, opts)
	if err != nil {
		return nil, err
	}
	_ = d.cache.Set(ctx, key, result, d.ttl)
	return result, nil
}
