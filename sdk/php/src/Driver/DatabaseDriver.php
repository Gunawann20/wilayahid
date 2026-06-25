<?php

declare(strict_types=1);

namespace WilayahID\Driver;

use PDO;
use WilayahID\Contract\DriverInterface;
use WilayahID\Exception\WilayahException;
use WilayahID\Support\SearchEngine;

final class DatabaseDriver implements DriverInterface
{
    private PDO $pdo;

    public function __construct(string $dsn, ?string $username = null, ?string $password = null)
    {
        $parsed = self::parseDsn($dsn);
        $this->pdo = new PDO($parsed['dsn'], $parsed['user'] ?? $username, $parsed['pass'] ?? $password, [
            PDO::ATTR_ERRMODE => PDO::ERRMODE_EXCEPTION,
            PDO::ATTR_DEFAULT_FETCH_MODE => PDO::FETCH_ASSOC,
        ]);
    }

    public function provinces(): array
    {
        $stmt = $this->pdo->query('SELECT id, code, name, aliases, is_active, effective_from, effective_until FROM provinces ORDER BY code');
        $rows = $stmt->fetchAll();
        return array_map([self::class, 'mapProvince'], $rows);
    }

    public function regencies(string $provinceId): array
    {
        $stmt = $this->pdo->prepare('SELECT id, province_id, code, name, is_active FROM regencies WHERE province_id = :id ORDER BY code');
        $stmt->execute(['id' => $provinceId]);
        return $stmt->fetchAll();
    }

    public function districts(string $regencyId): array
    {
        $stmt = $this->pdo->prepare('SELECT id, regency_id, code, name, is_active FROM districts WHERE regency_id = :id ORDER BY code');
        $stmt->execute(['id' => $regencyId]);
        return $stmt->fetchAll();
    }

    public function villages(string $districtId): array
    {
        $stmt = $this->pdo->prepare('SELECT id, district_id, code, name, is_active FROM villages WHERE district_id = :id ORDER BY code');
        $stmt->execute(['id' => $districtId]);
        return $stmt->fetchAll();
    }

    public function version(): array
    {
        return [
            'version' => 'database',
            'source' => 'postgresql',
            'release_date' => '',
            'total_provinces' => $this->count('provinces'),
            'total_regencies' => $this->count('regencies'),
            'total_districts' => $this->count('districts'),
            'total_villages' => $this->count('villages'),
        ];
    }

    public function search(string $query, int $limit = 20, int $offset = 0): array
    {
        $provinces = $this->provinces();
        $regencies = $this->allRegencies();
        $districts = $this->allDistricts();
        $villages = $this->allVillages();

        return SearchEngine::search($provinces, $regencies, $districts, $villages, $query, $limit, $offset);
    }

    /** @return array{dsn: string, user?: string, pass?: string} */
    private static function parseDsn(string $dsn): array
    {
        if (str_starts_with($dsn, 'postgres://') || str_starts_with($dsn, 'postgresql://')) {
            $parts = parse_url($dsn);
            if ($parts === false) {
                throw new WilayahException('invalid postgres dsn');
            }

            $host = $parts['host'] ?? 'localhost';
            $port = $parts['port'] ?? 5432;
            $db = ltrim($parts['path'] ?? '', '/');
            $user = $parts['user'] ?? null;
            $pass = $parts['pass'] ?? null;

            return [
                'dsn' => sprintf('pgsql:host=%s;port=%d;dbname=%s', $host, $port, $db),
                'user' => $user,
                'pass' => $pass,
            ];
        }

        return ['dsn' => $dsn];
    }

    private function count(string $table): int
    {
        $stmt = $this->pdo->query('SELECT COUNT(*) FROM ' . $table);
        return (int) $stmt->fetchColumn();
    }

    /** @return array<int, array<string, mixed>> */
    private function allRegencies(): array
    {
        return $this->pdo->query('SELECT id, province_id, code, name, is_active FROM regencies')->fetchAll();
    }

    /** @return array<int, array<string, mixed>> */
    private function allDistricts(): array
    {
        return $this->pdo->query('SELECT id, regency_id, code, name, is_active FROM districts')->fetchAll();
    }

    /** @return array<int, array<string, mixed>> */
    private function allVillages(): array
    {
        return $this->pdo->query('SELECT id, district_id, code, name, is_active FROM villages')->fetchAll();
    }

    /** @param array<string, mixed> $row */
    private static function mapProvince(array $row): array
    {
        $aliases = $row['aliases'] ?? '[]';
        if (is_string($aliases)) {
            $decoded = json_decode($aliases, true);
            $row['aliases'] = is_array($decoded) ? $decoded : [];
        }
        return $row;
    }
}
