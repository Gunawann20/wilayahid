<?php

declare(strict_types=1);

namespace WilayahID\Tests;

use PHPUnit\Framework\TestCase;
use WilayahID\Client;
use WilayahID\Exception\WilayahException;

final class ClientTest extends TestCase
{
    private string $fixture;

    protected function setUp(): void
    {
        $this->fixture = dirname(__DIR__, 3) . '/internal/validator/testdata';
    }

    public function testJsonModeProvinces(): void
    {
        $client = Client::json($this->fixture);
        $provinces = $client->provinces();
        $this->assertCount(1, $provinces);
        $this->assertSame('32', $provinces[0]['id']);
    }

    public function testJsonModeSearch(): void
    {
        $client = Client::json($this->fixture);
        $results = $client->search('jabar');
        $this->assertNotEmpty($results);
    }

    public function testJsonModeTree(): void
    {
        $client = Client::json($this->fixture);
        $tree = $client->tree('32', 2);
        $this->assertCount(1, $tree);
        $this->assertSame('province', $tree[0]['type']);
    }

    public function testJsonModeAncestors(): void
    {
        $client = Client::json($this->fixture);
        $chain = $client->ancestors('3201011001');
        $this->assertSame('village', $chain['type']);
        $this->assertCount(3, $chain['ancestors']);
    }

    public function testApiModeRequiresValidUrl(): void
    {
        $this->expectException(WilayahException::class);
        Client::api('');
    }
}
