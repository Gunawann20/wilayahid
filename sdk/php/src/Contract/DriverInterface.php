<?php

declare(strict_types=1);

namespace WilayahID\Contract;

interface DriverInterface
{
    /** @return array<int, array<string, mixed>> */
    public function provinces(): array;

    /** @return array<int, array<string, mixed>> */
    public function regencies(string $provinceId): array;

    /** @return array<int, array<string, mixed>> */
    public function districts(string $regencyId): array;

    /** @return array<int, array<string, mixed>> */
    public function villages(string $districtId): array;

    /** @return array<string, mixed> */
    public function version(): array;

    /**
     * @return array<int, array<string, mixed>>
     */
    public function search(string $query, int $limit = 20, int $offset = 0): array;
}
