package cache

import (
	"context"
	"time"
)

type Cache interface {
	Get(ctx context.Context, key string, dest any) (bool, error)
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

func KeyProvinces() string { return "wilayah:provinces" }

func KeyRegencies(provinceID string) string {
	return "wilayah:regencies:" + provinceID
}

func KeyDistricts(regencyID string) string {
	return "wilayah:districts:" + regencyID
}

func KeyVillages(districtID string) string {
	return "wilayah:villages:" + districtID
}

func KeySearch(query string, limit, offset int) string {
	return "wilayah:search:" + query + ":" + itoa(limit) + ":" + itoa(offset)
}

func KeyVersion() string { return "wilayah:version" }

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	buf := make([]byte, 0, 12)
	for v > 0 {
		buf = append([]byte{byte('0' + v%10)}, buf...)
		v /= 10
	}
	if neg {
		buf = append([]byte{'-'}, buf...)
	}
	return string(buf)
}
