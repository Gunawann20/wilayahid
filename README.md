# WilayahID

Platform data wilayah administratif Indonesia — dataset terstandarisasi, tervalidasi, dan terversi untuk kebutuhan aplikasi modern.

## Architecture

WilayahID mengadopsi pendekatan **Dataset First**, **Offline First**, dan **Driver Based Architecture**:

- **JSON Driver** — baca dataset lokal tanpa database
- **Database Driver** — PostgreSQL via GORM
- **API Driver** — HTTP client ke Public API `/v1`

## Quick Start

### Prerequisites

- Go 1.22+
- Docker (opsional, untuk PostgreSQL / Redis / CDN)
- Node.js 18+ / Python 3.10+ (opsional, untuk SDK tests)

### Validate dataset

```bash
make validate
```

### Run Public API

```bash
make api-run
curl http://localhost:3000/v1/provinces
curl "http://localhost:3000/v1/search?q=aceh"
```

### CDN distribution

```bash
make cdn-build
make cdn-serve
curl http://localhost:8080/manifest.json
```

## SDKs

| Language | Path | Modes |
|----------|------|-------|
| Go | `sdk/go/wilayah` | JSON, PostgreSQL, API |
| PHP | `sdk/php` | `Client::json()` / `::database()` / `::api()` |
| Node.js | `sdk/node` | `Wilayah.json()` / `.database()` / `.api()` |
| Python | `sdk/python` | `Wilayah.json()` / `.database()` / `.api()` |

```go
// JSON (offline)
client, _ := wilayah.New(wilayah.WithJSONDriver("data/datasets"))

// API
client, _ := wilayah.New(wilayah.WithAPI("http://localhost:3000/v1"))
```

```bash
make sdk-test
```

See [Multi-language SDK overview](docs/sdks.md).

## CLI Commands

| Command | Description |
|---------|-------------|
| `wilayah validate` | Validasi integritas dataset |
| `wilayah release build --from 2026.1 --to 2026.2` | Generate release & migration diff |
| `wilayah import postgres` | Import dataset ke PostgreSQL |
| `wilayah scaffold villages --provinces 11,32` | Buat file village kosong per provinsi |

## Project Structure

```
data/datasets/     # JSON dataset
cmd/cli/           # CLI tools
cmd/api/           # Public API (Fiber /v1)
internal/          # core platform (services, cache, drivers)
sdk/go/            # Go SDK
sdk/php/           # PHP SDK
sdk/node/          # Node.js SDK
sdk/python/        # Python SDK
dist/cdn/          # CDN bundle (generated)
migrations/        # Goose SQL migrations
deployments/       # Docker Compose
docs/              # Documentation
```

## Documentation

- [Installation modes](docs/installation.md)
- [API reference](docs/api.md)
- [Multi-language SDKs](docs/sdks.md)
- [CDN distribution](docs/cdn.md)
- [Dataset format](docs/dataset-format.md)
- [OpenAPI spec](docs/openapi.yaml)

## Phase 3 (Current)

- PHP, Node.js, Python SDKs (JSON, Database, API modes)
- CDN bundle builder + nginx static distribution
- SHA256 manifest for dataset integrity

Phase 4+: GeoJSON, postal codes, PostGIS integration.
