# WilayahID PHP SDK

PHP client for WilayahID with **JSON**, **Database**, and **API** installation modes.

## Installation

```bash
composer require wilayahid/wilayah
```

Requires PHP 8.1+, ext-json, ext-pdo (for database mode).

## Usage

### JSON mode (offline, local dataset)

```php
use WilayahID\Client;

$client = Client::json('/path/to/data/datasets');
$provinces = $client->provinces();
```

### Database mode (PostgreSQL)

```php
$client = Client::database('postgres://wilayahid:wilayahid@localhost:5432/wilayahid');
$regencies = $client->regencies('11');
```

### API mode (HTTP)

```php
$client = Client::api('http://localhost:3000/v1');
$results = $client->search('aceh');
```

### PRD facade

```php
use WilayahID\Wilayah;

$wilayah = Wilayah::json('data/datasets');
$tree = $wilayah->tree('11', 3);
```

## Methods

| Method | Description |
|--------|-------------|
| `provinces()` | List all provinces |
| `regencies($provinceId)` | Regencies in a province |
| `districts($regencyId)` | Districts in a regency |
| `villages($districtId)` | Villages in a district |
| `search($query, $limit, $offset)` | Search by name/alias/code |
| `version()` | Dataset metadata |
| `tree($id, $depth)` | Administrative tree |
| `ancestors($id)` | Ancestor chain |
