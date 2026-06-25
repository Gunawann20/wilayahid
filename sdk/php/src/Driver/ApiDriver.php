<?php

declare(strict_types=1);

namespace WilayahID\Driver;

use WilayahID\Contract\DriverInterface;
use WilayahID\Exception\WilayahException;

final class ApiDriver implements DriverInterface
{
    public function __construct(
        private readonly string $baseUrl,
        private readonly int $timeoutSeconds = 30,
    ) {
        if (rtrim(trim($this->baseUrl), '/') === '') {
            throw new WilayahException('baseUrl is required');
        }
    }

    public function provinces(): array
    {
        return $this->get('/provinces');
    }

    public function regencies(string $provinceId): array
    {
        return $this->get('/provinces/' . rawurlencode($provinceId) . '/regencies');
    }

    public function districts(string $regencyId): array
    {
        return $this->get('/regencies/' . rawurlencode($regencyId) . '/districts');
    }

    public function villages(string $districtId): array
    {
        return $this->get('/districts/' . rawurlencode($districtId) . '/villages');
    }

    public function version(): array
    {
        return $this->get('/version');
    }

    public function search(string $query, int $limit = 20, int $offset = 0): array
    {
        $params = http_build_query(['q' => $query, 'limit' => $limit, 'offset' => $offset]);
        return $this->get('/search?' . $params);
    }

    public function tree(?string $id = null, int $depth = 1): array
    {
        $params = ['depth' => $depth];
        if ($id !== null && $id !== '') {
            $params['id'] = $id;
        }
        return $this->get('/tree?' . http_build_query($params));
    }

    public function ancestors(string $id): array
    {
        return $this->get('/ancestors?' . http_build_query(['id' => $id]));
    }

    /** @return array<mixed> */
    private function get(string $path): array
    {
        $baseUrl = rtrim(trim($this->baseUrl), '/');
        $url = $baseUrl . $path;

        $context = stream_context_create([
            'http' => [
                'method' => 'GET',
                'timeout' => $this->timeoutSeconds,
                'header' => "Accept: application/json\r\n",
                'ignore_errors' => true,
            ],
        ]);

        $body = file_get_contents($url, false, $context);
        if ($body === false) {
            throw new WilayahException('request failed: ' . $url);
        }

        $statusLine = $http_response_header[0] ?? '';
        $statusCode = 0;
        if (preg_match('/\s(\d{3})\s/', $statusLine, $matches)) {
            $statusCode = (int) $matches[1];
        }

        $decoded = json_decode($body, true);
        if (!is_array($decoded)) {
            throw new WilayahException('invalid JSON response');
        }

        if ($statusCode >= 400) {
            $message = $decoded['error']['message'] ?? ('HTTP ' . $statusCode);
            $code = $decoded['error']['code'] ?? 'api_error';
            throw new WilayahException($code . ': ' . $message, $statusCode);
        }

        return $decoded;
    }
}
