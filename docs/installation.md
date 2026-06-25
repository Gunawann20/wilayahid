# Installation Modes

WilayahID supports three installation modes across all SDKs (Go, PHP, Node.js, Python).

## JSON Mode

Best for frontend, scripts, and lightweight apps. Reads local dataset files — no database or API required.

### Go

```go
client, err := wilayah.New(wilayah.WithJSONDriver("data/datasets"))
```

### PHP

```php
$client = \WilayahID\Client::json('data/datasets');
// or
$wilayah = \WilayahID\Wilayah::json('data/datasets');
```

### Node.js

```javascript
const client = Wilayah.json('data/datasets');
```

### Python

```python
client = Wilayah.json("data/datasets")
```

## Database Mode

Best for ERP, CRM, hospital systems, and enterprise apps.

1. Start PostgreSQL (`make dev-up`)
2. Import dataset:

```bash
go run ./cmd/cli import postgres --path data/datasets
```

3. Connect via SDK:

### Go

```go
client, err := wilayah.New(wilayah.WithPostgres(dsn))
```

### PHP

```php
$client = \WilayahID\Client::database('postgres://wilayahid:wilayahid@localhost:5432/wilayahid');
```

### Node.js

```javascript
const client = Wilayah.database('postgres://wilayahid:wilayahid@localhost:5432/wilayahid');
```

### Python

```python
client = Wilayah.database("postgres://wilayahid:wilayahid@localhost:5432/wilayahid")
```

## API Mode

Best for mobile apps and external integrations without local dataset.

1. Start the Public API:

```bash
make api-run          # backend: JSON files
make api-run-db       # backend: PostgreSQL
```

2. Use SDK:

### Go

```go
client, err := wilayah.New(wilayah.WithAPI("http://localhost:3000/v1"))
```

### PHP

```php
$client = \WilayahID\Client::api('http://localhost:3000/v1');
```

### Node.js

```javascript
const client = Wilayah.api('http://localhost:3000/v1');
```

### Python

```python
client = Wilayah.api("http://localhost:3000/v1")
```

Production base URL: `https://api.wilayah.id/v1`

## Cache (Optional)

Configure via `configs/config.yaml` or environment when running the API server:

| Type | Config | Description |
|------|--------|-------------|
| `null` | default | No caching |
| `file` | `WILAYAHID_CACHE_TYPE=file` | Disk cache for dev |
| `redis` | `WILAYAHID_CACHE_TYPE=redis` | Redis cache (`make dev-up-cache`) |

See [API reference](api.md) for full configuration options.

## Multi-language SDK overview

See [SDK overview](sdks.md) for method comparison across languages.
