<?php

declare(strict_types=1);

namespace WilayahID;

use WilayahID\Contract\DriverInterface;
use WilayahID\Driver\ApiDriver;
use WilayahID\Driver\DatabaseDriver;
use WilayahID\Driver\JsonDriver;
use WilayahID\Service\WilayahService;

final class Client
{
    private WilayahService $service;
    private ?ApiDriver $apiDriver;

    private function __construct(DriverInterface $driver, ?ApiDriver $apiDriver = null)
    {
        $this->service = new WilayahService($driver);
        $this->apiDriver = $apiDriver;
    }

    public static function api(string $baseUrl, int $timeoutSeconds = 30): self
    {
        $driver = new ApiDriver($baseUrl, $timeoutSeconds);
        return new self($driver, $driver);
    }

    public static function json(string $datasetPath): self
    {
        return new self(new JsonDriver($datasetPath));
    }

    public static function database(string $dsn, ?string $username = null, ?string $password = null): self
    {
        return new self(new DatabaseDriver($dsn, $username, $password));
    }

    public function provinces(): array
    {
        return $this->service->provinces();
    }

    public function regencies(string $provinceId): array
    {
        return $this->service->regencies($provinceId);
    }

    public function districts(string $regencyId): array
    {
        return $this->service->districts($regencyId);
    }

    public function villages(string $districtId): array
    {
        return $this->service->villages($districtId);
    }

    public function version(): array
    {
        return $this->service->version();
    }

    public function search(string $query, int $limit = 20, int $offset = 0): array
    {
        return $this->service->search($query, $limit, $offset);
    }

    public function tree(?string $id = null, int $depth = 1): array
    {
        if ($this->apiDriver !== null) {
            return $this->apiDriver->tree($id, $depth);
        }
        return $this->service->tree($id, $depth);
    }

    public function ancestors(string $id): array
    {
        if ($this->apiDriver !== null) {
            return $this->apiDriver->ancestors($id);
        }
        return $this->service->ancestors($id);
    }
}
