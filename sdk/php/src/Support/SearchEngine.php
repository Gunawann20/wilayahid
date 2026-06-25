<?php

declare(strict_types=1);

namespace WilayahID\Support;

final class SearchEngine
{
    /**
     * @param array<int, array<string, mixed>> $provinces
     * @param array<int, array<string, mixed>> $regencies
     * @param array<int, array<string, mixed>> $districts
     * @param array<int, array<string, mixed>> $villages
     * @return array<int, array<string, mixed>>
     */
    public static function search(
        array $provinces,
        array $regencies,
        array $districts,
        array $villages,
        string $query,
        int $limit = 20,
        int $offset = 0,
    ): array {
        $query = strtolower(trim($query));
        if ($query === '') {
            return [];
        }

        $provinceById = [];
        foreach ($provinces as $p) {
            $provinceById[(string) $p['id']] = $p;
        }
        $regencyById = [];
        foreach ($regencies as $r) {
            $regencyById[(string) $r['id']] = $r;
        }
        $districtById = [];
        foreach ($districts as $d) {
            $districtById[(string) $d['id']] = $d;
        }

        $results = [];

        foreach ($provinces as $p) {
            if (self::matchProvince($p, $query)) {
                $results[] = ['type' => 'province', 'id' => $p['id'], 'code' => $p['code'], 'name' => $p['name'], 'path' => $p['name']];
            }
        }
        foreach ($regencies as $r) {
            if (self::matchSimple($r, $query)) {
                $results[] = ['type' => 'regency', 'id' => $r['id'], 'code' => $r['code'], 'name' => $r['name'], 'path' => self::regencyPath($r, $provinceById)];
            }
        }
        foreach ($districts as $d) {
            if (self::matchSimple($d, $query)) {
                $results[] = ['type' => 'district', 'id' => $d['id'], 'code' => $d['code'], 'name' => $d['name'], 'path' => self::districtPath($d, $regencyById, $provinceById)];
            }
        }
        foreach ($villages as $v) {
            if (self::matchSimple($v, $query)) {
                $results[] = ['type' => 'village', 'id' => $v['id'], 'code' => $v['code'], 'name' => $v['name'], 'path' => self::villagePath($v, $districtById, $regencyById, $provinceById)];
            }
        }

        if ($offset >= count($results)) {
            return [];
        }

        return array_slice($results, $offset, $limit > 0 ? $limit : 20);
    }

    /** @param array<string, mixed> $item */
    private static function matchProvince(array $item, string $query): bool
    {
        if (self::matchSimple($item, $query)) {
            return true;
        }
        foreach ($item['aliases'] ?? [] as $alias) {
            if (str_contains(strtolower((string) $alias), $query)) {
                return true;
            }
        }
        return false;
    }

    /** @param array<string, mixed> $item */
    private static function matchSimple(array $item, string $query): bool
    {
        return str_contains(strtolower((string) $item['name']), $query)
            || str_contains(strtolower((string) $item['code']), $query);
    }

    /** @param array<string, array<string, mixed>> $provinceById */
    private static function regencyPath(array $r, array $provinceById): string
    {
        $pid = (string) $r['province_id'];
        if (isset($provinceById[$pid])) {
            return $provinceById[$pid]['name'] . ' > ' . $r['name'];
        }
        return (string) $r['name'];
    }

    /** @param array<string, array<string, mixed>> $regencyById @param array<string, array<string, mixed>> $provinceById */
    private static function districtPath(array $d, array $regencyById, array $provinceById): string
    {
        $rid = (string) $d['regency_id'];
        if (isset($regencyById[$rid])) {
            return self::regencyPath($regencyById[$rid], $provinceById) . ' > ' . $d['name'];
        }
        return (string) $d['name'];
    }

    /** @param array<string, array<string, mixed>> $districtById */
    private static function villagePath(array $v, array $districtById, array $regencyById, array $provinceById): string
    {
        $did = (string) $v['district_id'];
        if (isset($districtById[$did])) {
            return self::districtPath($districtById[$did], $regencyById, $provinceById) . ' > ' . $v['name'];
        }
        return (string) $v['name'];
    }
}
