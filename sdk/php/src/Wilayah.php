<?php

declare(strict_types=1);

namespace WilayahID;

/** PRD-compatible facade with static factories for all installation modes. */
final class Wilayah
{
    public function __construct(private readonly Client $client)
    {
    }

    public static function api(string $baseUrl, int $timeoutSeconds = 30): self
    {
        return new self(Client::api($baseUrl, $timeoutSeconds));
    }

    public static function json(string $datasetPath): self
    {
        return new self(Client::json($datasetPath));
    }

    public static function database(string $dsn, ?string $username = null, ?string $password = null): self
    {
        return new self(Client::database($dsn, $username, $password));
    }

    /** @deprecated Use Wilayah::api() */
    public static function create(string $baseUrl): self
    {
        return self::api($baseUrl);
    }

    public function provinces(): array
    {
        return $this->client->provinces();
    }

    public function regencies(string $provinceId): array
    {
        return $this->client->regencies($provinceId);
    }

    public function districts(string $regencyId): array
    {
        return $this->client->districts($regencyId);
    }

    public function villages(string $districtId): array
    {
        return $this->client->villages($districtId);
    }

    public function version(): array
    {
        return $this->client->version();
    }

    public function search(string $query, int $limit = 20, int $offset = 0): array
    {
        return $this->client->search($query, $limit, $offset);
    }

    public function tree(?string $id = null, int $depth = 1): array
    {
        return $this->client->tree($id, $depth);
    }

    public function ancestors(string $id): array
    {
        return $this->client->ancestors($id);
    }
}
