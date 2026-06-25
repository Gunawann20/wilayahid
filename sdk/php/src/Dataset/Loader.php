<?php

declare(strict_types=1);

namespace WilayahID\Dataset;

use WilayahID\Exception\WilayahException;

final class Loader
{
    /** @var array<int, array<string, mixed>> */
    private array $provinces = [];

    /** @var array<int, array<string, mixed>> */
    private array $regencies = [];

    /** @var array<int, array<string, mixed>> */
    private array $districts = [];

    /** @var array<string, mixed> */
    private array $metadata = [];

    /** @var array<string, array<int, array<string, mixed>>> */
    private array $villageCache = [];

    public function __construct(private readonly string $path)
    {
        $this->provinces = $this->readJson('provinces.json');
        $this->regencies = $this->readJson('regencies.json');
        $this->districts = $this->readJson('districts.json');
        $this->metadata = $this->readObject('metadata.json');
    }

    /** @return array<int, array<string, mixed>> */
    public function provinces(): array
    {
        return $this->provinces;
    }

    /** @return array<int, array<string, mixed>> */
    public function regencies(): array
    {
        return $this->regencies;
    }

    /** @return array<int, array<string, mixed>> */
    public function districts(): array
    {
        return $this->districts;
    }

    /** @return array<string, mixed> */
    public function metadata(): array
    {
        return $this->metadata;
    }

    /** @return array<int, array<string, mixed>> */
    public function villagesForProvince(string $provinceCode): array
    {
        if (isset($this->villageCache[$provinceCode])) {
            return $this->villageCache[$provinceCode];
        }

        $file = rtrim($this->path, '/') . '/villages/' . $provinceCode . '.json';
        if (!is_file($file)) {
            $this->villageCache[$provinceCode] = [];
            return [];
        }

        $data = $this->decodeFile($file);
        $this->villageCache[$provinceCode] = $data;
        return $data;
    }

    /** @return array<int, array<string, mixed>> */
    public function allVillages(): array
    {
        $codes = [];
        foreach ($this->provinces as $province) {
            $codes[(string) $province['code']] = true;
        }

        $villagesDir = rtrim($this->path, '/') . '/villages';
        if (is_dir($villagesDir)) {
            foreach (scandir($villagesDir) ?: [] as $entry) {
                if (str_ends_with($entry, '.json')) {
                    $codes[substr($entry, 0, -5)] = true;
                }
            }
        }

        $all = [];
        foreach (array_keys($codes) as $code) {
            array_push($all, ...$this->villagesForProvince($code));
        }

        return $all;
    }

    /** @return array<int, array<string, mixed>> */
    private function readJson(string $filename): array
    {
        $decoded = $this->readRaw($filename);
        if (!array_is_list($decoded) && $decoded !== []) {
            throw new WilayahException('expected JSON array: ' . $filename);
        }
        return $decoded;
    }

    /** @return array<string, mixed> */
    private function readObject(string $filename): array
    {
        $decoded = $this->readRaw($filename);
        if (!is_array($decoded) || array_is_list($decoded)) {
            throw new WilayahException('expected JSON object: ' . $filename);
        }
        return $decoded;
    }

    /** @return array<mixed> */
    private function readRaw(string $filename): array
    {
        $file = rtrim($this->path, '/') . '/' . $filename;
        return $this->decodeFile($file);
    }

    /** @return array<mixed> */
    private function decodeFile(string $file): array
    {
        if (!is_file($file)) {
            throw new WilayahException('dataset file not found: ' . $file);
        }

        $body = file_get_contents($file);
        if ($body === false) {
            throw new WilayahException('failed to read: ' . $file);
        }

        $decoded = json_decode($body, true);
        if (!is_array($decoded)) {
            throw new WilayahException('invalid JSON: ' . $file);
        }

        return $decoded;
    }
}
