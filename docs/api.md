# WilayahID API

Base URL: `http://localhost:3000/v1`

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/v1/provinces` | List all provinces |
| GET | `/v1/provinces/{id}/regencies` | Regencies in a province |
| GET | `/v1/regencies/{id}/districts` | Districts in a regency |
| GET | `/v1/districts/{id}/villages` | Villages in a district |
| GET | `/v1/search?q=` | Search by name, alias, or code |
| GET | `/v1/version` | Dataset metadata |
| GET | `/v1/tree?id=&depth=` | Administrative tree |
| GET | `/v1/ancestors?id=` | Ancestor chain for an ID |
| GET | `/v1/openapi.json` | OpenAPI specification |
| GET | `/v1/docs` | Swagger UI |

## Examples

```bash
# Start API (JSON driver)
make api-run

# Provinces
curl http://localhost:3000/v1/provinces

# Search
curl "http://localhost:3000/v1/search?q=aceh"

# Tree (province with 3 levels)
curl "http://localhost:3000/v1/tree?id=11&depth=3"

# Ancestors
curl "http://localhost:3000/v1/ancestors?id=1101012001"
```

## Configuration

Environment variables (prefix `WILAYAHID_`):

| Variable | Default | Description |
|----------|---------|-------------|
| `WILAYAHID_API_DRIVER` | `json` | Data source: `json` or `postgres` |
| `WILAYAHID_CACHE_TYPE` | `null` | Cache: `null`, `file`, or `redis` |
| `WILAYAHID_API_PORT` | `3000` | API port |
| `WILAYAHID_API_RATE_LIMIT` | `100` | Requests per minute per IP |

See [`configs/config.yaml`](../configs/config.yaml) for full options.

## Error Format

```json
{
  "error": {
    "code": "not_found",
    "message": "village not found: 9999999999"
  }
}
```
