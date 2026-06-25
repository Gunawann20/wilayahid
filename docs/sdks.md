# Multi-language SDK Overview

WilayahID provides SDKs for four languages with a uniform API surface and **three installation modes** each.

## Installation Modes

| Mode | Description | Factory |
|------|-------------|---------|
| **JSON** | Read local `data/datasets/` | `::json()` / `.json()` |
| **Database** | Connect to PostgreSQL | `::database()` / `.database()` |
| **API** | HTTP to Public API `/v1` | `::api()` / `.api()` |

## Factory Methods

| Language | JSON | Database | API |
|----------|------|----------|-----|
| Go | `wilayah.WithJSONDriver(path)` | `wilayah.WithPostgres(dsn)` | `wilayah.WithAPI(url)` |
| PHP | `Client::json($path)` | `Client::database($dsn)` | `Client::api($url)` |
| Node.js | `Wilayah.json(path)` | `Wilayah.database(dsn)` | `Wilayah.api(url)` |
| Python | `Wilayah.json(path)` | `Wilayah.database(dsn)` | `Wilayah.api(url)` |

## Uniform Methods

| Go | PHP | Node.js | Python |
|----|-----|---------|--------|
| `client.Provinces(ctx)` | `$client->provinces()` | `client.provinces()` | `client.provinces()` |
| `client.Regencies(ctx, id)` | `$client->regencies($id)` | `client.regencies(id)` | `client.regencies(id)` |
| `client.Districts(ctx, id)` | `$client->districts($id)` | `client.districts(id)` | `client.districts(id)` |
| `client.Villages(ctx, id)` | `$client->villages($id)` | `client.villages(id)` | `client.villages(id)` |
| `client.Search(ctx, q, opts)` | `$client->search($q)` | `client.search(q)` | `client.search(q)` |
| `client.Version(ctx)` | `$client->version()` | `client.version()` | `client.version()` |
| `client.Tree(ctx, id, depth)` | `$client->tree($id, $depth)` | `client.tree(id, depth)` | `client.tree(id, depth)` |
| `client.Ancestors(ctx, id)` | `$client->ancestors($id)` | `client.ancestors(id)` | `client.ancestors(id)` |

## Quick Examples

### JSON mode (offline)

```php
$client = \WilayahID\Client::json('data/datasets');
```

```javascript
const client = Wilayah.json('data/datasets');
```

```python
client = Wilayah.json("data/datasets")
```

### Database mode

```php
$client = \WilayahID\Client::database('postgres://wilayahid:wilayahid@localhost:5432/wilayahid');
```

### API mode

```php
$client = \WilayahID\Client::api('http://localhost:3000/v1');
```

See language-specific READMEs in `sdk/go/`, `sdk/php/`, `sdk/node/`, `sdk/python/`.
