<?php

declare(strict_types=1);

namespace WilayahID\Service;

use WilayahID\Contract\DriverInterface;
use WilayahID\Exception\WilayahException;

final class WilayahService
{
    public function __construct(private readonly DriverInterface $driver)
    {
    }

    public function provinces(): array
    {
        return $this->driver->provinces();
    }

    public function regencies(string $provinceId): array
    {
        return $this->driver->regencies($provinceId);
    }

    public function districts(string $regencyId): array
    {
        return $this->driver->districts($regencyId);
    }

    public function villages(string $districtId): array
    {
        return $this->driver->villages($districtId);
    }

    public function version(): array
    {
        return $this->driver->version();
    }

    public function search(string $query, int $limit = 20, int $offset = 0): array
    {
        return $this->driver->search($query, $limit, $offset);
    }

    public function tree(?string $id = null, int $depth = 1): array
    {
        if ($depth <= 0) {
            $depth = 1;
        }

        if ($id === null || $id === '') {
            $nodes = [];
            foreach ($this->driver->provinces() as $province) {
                $node = [
                    'id' => $province['id'],
                    'type' => 'province',
                    'code' => $province['code'],
                    'name' => $province['name'],
                ];
                if ($depth > 1) {
                    $node['children'] = $this->buildProvinceChildren($province, $depth - 1);
                }
                $nodes[] = $node;
            }
            return $nodes;
        }

        $type = self::inferEntityType($id);
        return [$this->buildNode($id, $type, $depth)];
    }

    public function ancestors(string $id): array
    {
        $type = self::inferEntityType($id);

        return match ($type) {
            'province' => $this->ancestorProvince($id),
            'regency' => $this->ancestorRegency($id),
            'district' => $this->ancestorDistrict($id),
            'village' => $this->ancestorVillage($id),
            default => throw new WilayahException('unsupported entity type'),
        };
    }

    private static function inferEntityType(string $id): string
    {
        return match (strlen($id)) {
            2 => 'province',
            4 => 'regency',
            6 => 'district',
            10 => 'village',
            default => throw new WilayahException('invalid wilayah id: ' . $id),
        };
    }

    /** @param array<string, mixed> $province */
    private function buildProvinceChildren(array $province, int $depth): array
    {
        $children = [];
        foreach ($this->driver->regencies((string) $province['id']) as $regency) {
            $node = [
                'id' => $regency['id'],
                'type' => 'regency',
                'code' => $regency['code'],
                'name' => $regency['name'],
            ];
            if ($depth > 1) {
                $node['children'] = $this->buildRegencyChildren($regency, $depth - 1);
            }
            $children[] = $node;
        }
        return $children;
    }

    /** @param array<string, mixed> $regency */
    private function buildRegencyChildren(array $regency, int $depth): array
    {
        $children = [];
        foreach ($this->driver->districts((string) $regency['id']) as $district) {
            $node = [
                'id' => $district['id'],
                'type' => 'district',
                'code' => $district['code'],
                'name' => $district['name'],
            ];
            if ($depth > 1) {
                $node['children'] = $this->buildDistrictChildren($district);
            }
            $children[] = $node;
        }
        return $children;
    }

    /** @param array<string, mixed> $district */
    private function buildDistrictChildren(array $district): array
    {
        $children = [];
        foreach ($this->driver->villages((string) $district['id']) as $village) {
            $children[] = [
                'id' => $village['id'],
                'type' => 'village',
                'code' => $village['code'],
                'name' => $village['name'],
            ];
        }
        return $children;
    }

    private function buildNode(string $id, string $type, int $depth): array
    {
        if ($type === 'province') {
            foreach ($this->driver->provinces() as $province) {
                if ((string) $province['id'] !== $id) {
                    continue;
                }
                $node = [
                    'id' => $province['id'],
                    'type' => 'province',
                    'code' => $province['code'],
                    'name' => $province['name'],
                ];
                if ($depth > 1) {
                    $node['children'] = $this->buildProvinceChildren($province, $depth - 1);
                }
                return $node;
            }
            throw new WilayahException('province not found: ' . $id);
        }

        if ($type === 'regency') {
            [$regency] = $this->findRegency($id);
            $node = [
                'id' => $regency['id'],
                'type' => 'regency',
                'code' => $regency['code'],
                'name' => $regency['name'],
            ];
            if ($depth > 1) {
                $node['children'] = $this->buildRegencyChildren($regency, $depth - 1);
            }
            return $node;
        }

        if ($type === 'district') {
            [$district] = $this->findDistrict($id);
            $node = [
                'id' => $district['id'],
                'type' => 'district',
                'code' => $district['code'],
                'name' => $district['name'],
            ];
            if ($depth > 1) {
                $node['children'] = $this->buildDistrictChildren($district);
            }
            return $node;
        }

        [$village] = $this->findVillage($id);
        return [
            'id' => $village['id'],
            'type' => 'village',
            'code' => $village['code'],
            'name' => $village['name'],
        ];
    }

    private function ancestorProvince(string $id): array
    {
        foreach ($this->driver->provinces() as $province) {
            if ((string) $province['id'] === $id) {
                return [
                    'id' => $province['id'],
                    'type' => 'province',
                    'code' => $province['code'],
                    'name' => $province['name'],
                    'ancestors' => [],
                ];
            }
        }
        throw new WilayahException('province not found: ' . $id);
    }

    private function ancestorRegency(string $id): array
    {
        [$regency, $ancestors] = $this->findRegency($id);
        return [
            'id' => $regency['id'],
            'type' => 'regency',
            'code' => $regency['code'],
            'name' => $regency['name'],
            'ancestors' => $ancestors,
        ];
    }

    private function ancestorDistrict(string $id): array
    {
        [$district, $ancestors] = $this->findDistrict($id);
        return [
            'id' => $district['id'],
            'type' => 'district',
            'code' => $district['code'],
            'name' => $district['name'],
            'ancestors' => $ancestors,
        ];
    }

    private function ancestorVillage(string $id): array
    {
        [$village, $ancestors] = $this->findVillage($id);
        return [
            'id' => $village['id'],
            'type' => 'village',
            'code' => $village['code'],
            'name' => $village['name'],
            'ancestors' => $ancestors,
        ];
    }

    /** @return array{0: array<string, mixed>, 1: array<int, array<string, mixed>>} */
    private function findRegency(string $id): array
    {
        foreach ($this->driver->provinces() as $province) {
            foreach ($this->driver->regencies((string) $province['id']) as $regency) {
                if ((string) $regency['id'] === $id) {
                    return [$regency, [[
                        'type' => 'province',
                        'id' => $province['id'],
                        'code' => $province['code'],
                        'name' => $province['name'],
                    ]]];
                }
            }
        }
        throw new WilayahException('regency not found: ' . $id);
    }

    /** @return array{0: array<string, mixed>, 1: array<int, array<string, mixed>>} */
    private function findDistrict(string $id): array
    {
        foreach ($this->driver->provinces() as $province) {
            foreach ($this->driver->regencies((string) $province['id']) as $regency) {
                foreach ($this->driver->districts((string) $regency['id']) as $district) {
                    if ((string) $district['id'] === $id) {
                        return [$district, [
                            ['type' => 'province', 'id' => $province['id'], 'code' => $province['code'], 'name' => $province['name']],
                            ['type' => 'regency', 'id' => $regency['id'], 'code' => $regency['code'], 'name' => $regency['name']],
                        ]];
                    }
                }
            }
        }
        throw new WilayahException('district not found: ' . $id);
    }

    /** @return array{0: array<string, mixed>, 1: array<int, array<string, mixed>>} */
    private function findVillage(string $id): array
    {
        foreach ($this->driver->provinces() as $province) {
            foreach ($this->driver->regencies((string) $province['id']) as $regency) {
                foreach ($this->driver->districts((string) $regency['id']) as $district) {
                    foreach ($this->driver->villages((string) $district['id']) as $village) {
                        if ((string) $village['id'] === $id) {
                            return [$village, [
                                ['type' => 'province', 'id' => $province['id'], 'code' => $province['code'], 'name' => $province['name']],
                                ['type' => 'regency', 'id' => $regency['id'], 'code' => $regency['code'], 'name' => $regency['name']],
                                ['type' => 'district', 'id' => $district['id'], 'code' => $district['code'], 'name' => $district['name']],
                            ]];
                        }
                    }
                }
            }
        }
        throw new WilayahException('village not found: ' . $id);
    }
}
