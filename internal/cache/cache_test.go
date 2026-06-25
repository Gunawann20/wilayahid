package cache_test

import (
	"context"
	"testing"
	"time"

	"wilayahid/internal/cache"
	"wilayahid/internal/domain"
	"wilayahid/internal/drivers"
)

func TestNullCacheTransparent(t *testing.T) {
	c := cache.NewNull()
	ctx := context.Background()

	var dest string
	ok, err := c.Get(ctx, "key", &dest)
	if err != nil || ok {
		t.Fatalf("null cache get should miss")
	}
	if err := c.Set(ctx, "key", "value", time.Minute); err != nil {
		t.Fatal(err)
	}
}

func TestFileCacheHitMiss(t *testing.T) {
	dir := t.TempDir()
	c, err := cache.NewFile(dir)
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	value := []domain.Province{{ID: "11", Code: "11", Name: "Aceh", IsActive: true}}

	if err := c.Set(ctx, cache.KeyProvinces(), value, time.Minute); err != nil {
		t.Fatal(err)
	}

	var cached []domain.Province
	ok, err := c.Get(ctx, cache.KeyProvinces(), &cached)
	if err != nil || !ok {
		t.Fatalf("expected cache hit, ok=%v err=%v", ok, err)
	}
	if len(cached) != 1 || cached[0].Name != "Aceh" {
		t.Fatalf("unexpected cached value: %+v", cached)
	}
}

func TestCachedDriver(t *testing.T) {
	inner := &stubDriver{provinces: []domain.Province{{ID: "11", Code: "11", Name: "Aceh", IsActive: true}}}
	fileCache, err := cache.NewFile(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	driver := cache.WrapDriver(inner, fileCache, time.Minute)
	ctx := context.Background()

	first, err := driver.Provinces(ctx)
	if err != nil || len(first) != 1 {
		t.Fatalf("first call: %v %+v", err, first)
	}
	second, err := driver.Provinces(ctx)
	if err != nil || len(second) != 1 {
		t.Fatalf("second call: %v %+v", err, second)
	}
	if inner.calls != 1 {
		t.Fatalf("expected 1 underlying call, got %d", inner.calls)
	}
}

type stubDriver struct {
	provinces []domain.Province
	calls     int
}

func (s *stubDriver) Provinces(ctx context.Context) ([]domain.Province, error) {
	s.calls++
	return s.provinces, nil
}

func (s *stubDriver) Regencies(ctx context.Context, provinceID string) ([]domain.Regency, error) {
	return nil, nil
}

func (s *stubDriver) Districts(ctx context.Context, regencyID string) ([]domain.District, error) {
	return nil, nil
}

func (s *stubDriver) Villages(ctx context.Context, districtID string) ([]domain.Village, error) {
	return nil, nil
}

func (s *stubDriver) Version(ctx context.Context) (domain.Metadata, error) {
	return domain.Metadata{}, nil
}

func (s *stubDriver) Search(ctx context.Context, query string, opts drivers.SearchOptions) ([]drivers.SearchResult, error) {
	return nil, nil
}
