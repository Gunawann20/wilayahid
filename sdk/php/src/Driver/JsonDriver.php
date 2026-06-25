<?php

declare(strict_types=1);

namespace WilayahID\Driver;

use WilayahID\Contract\DriverInterface;
use WilayahID\Dataset\Loader;
use WilayahID\Exception\WilayahException;
use WilayahID\Support\SearchEngine;

final class JsonDriver implements DriverInterface
{
    private Loader $dataset;

    public function __construct(string $datasetPath)
    {
        $this->dataset = new Loader($datasetPath);
    }

    public function provinces(): array
    {
        return $this->dataset->provinces();
    }

    public function regencies(string $provinceId): array
    {
        return array_values(array_filter(
            $this->dataset->regencies(),
            static fn (array $r): bool => (string) $r['province_id'] === $provinceId,
        ));
    }

    public function districts(string $regencyId): array
    {
        return array_values(array_filter(
            $this->dataset->districts(),
            static fn (array $d): bool => (string) $d['regency_id'] === $regencyId,
        ));
    }

    public function villages(string $districtId): array
    {
        $district = $this->findDistrict($districtId);
        if ($district === null) {
            throw new WilayahException('district not found: ' . $districtId);
        }

        $regency = $this->findRegency((string) $district['regency_id']);
        if ($regency === null) {
            throw new WilayahException('regency not found: ' . $district['regency_id']);
        }

        $province = $this->findProvince((string) $regency['province_id']);
        if ($province === null) {
            throw new WilayahException('province not found: ' . $regency['province_id']);
        }

        $villages = $this->dataset->villagesForProvince((string) $province['code']);
        return array_values(array_filter(
            $villages,
            static fn (array $v): bool => (string) $v['district_id'] === $districtId,
        ));
    }

    public function version(): array
    {
        return $this->dataset->metadata();
    }

    public function search(string $query, int $limit = 20, int $offset = 0): array
    {
        return SearchEngine::search(
            $this->dataset->provinces(),
            $this->dataset->regencies(),
            $this->dataset->districts(),
            $this->dataset->allVillages(),
            $query,
            $limit,
            $offset,
        );
    }

    /** @return array<string, mixed>|null */
    private function findProvince(string $id): ?array
    {
        foreach ($this->dataset->provinces() as $p) {
            if ((string) $p['id'] === $id) {
                return $p;
            }
        }
        return null;
    }

    /** @return array<string, mixed>|null */
    private function findRegency(string $id): ?array
    {
        foreach ($this->dataset->regencies() as $r) {
            if ((string) $r['id'] === $id) {
                return $r;
            }
        }
        return null;
    }

    /** @return array<string, mixed>|null */
    private function findDistrict(string $id): ?array
    {
        foreach ($this->dataset->districts() as $d) {
            if ((string) $d['id'] === $id) {
                return $d;
            }
        }
        return null;
    }
}
