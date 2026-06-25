# Dataset Format

Dataset files live under `data/datasets/`.

## Files

| File | Description |
|------|-------------|
| `provinces.json` | All provinces |
| `regencies.json` | All regencies/kota |
| `districts.json` | All kecamatan |
| `villages/{province_code}.json` | Villages grouped by province code |
| `metadata.json` | Version and record counts |
| `releases/{version}.json` | Release changelog |
| `migrations/{from}_to_{to}.json` | Incremental migration diff |

## Province

```json
{
  "id": "32",
  "code": "32",
  "name": "Jawa Barat",
  "aliases": ["Jabar"],
  "is_active": true,
  "effective_from": "2000-01-01",
  "effective_until": null
}
```

## Regency

```json
{
  "id": "3201",
  "province_id": "32",
  "code": "3201",
  "name": "Kabupaten Bogor",
  "is_active": true
}
```

## District

```json
{
  "id": "320101",
  "regency_id": "3201",
  "code": "320101",
  "name": "Cibinong",
  "is_active": true
}
```

## Village

```json
{
  "id": "3201011001",
  "district_id": "320101",
  "code": "3201011001",
  "name": "Ciriung",
  "is_active": true
}
```

## Metadata

```json
{
  "version": "2026.1",
  "source": "Kemendagri",
  "release_date": "2026-01-01",
  "total_provinces": 38,
  "total_regencies": 514,
  "total_districts": 7230,
  "total_villages": 83500
}
```

## Validation Rules

Run `wilayah validate` before committing dataset changes.

- Unique `id` and `code` per level
- Valid parent hierarchy
- No orphan records
- Metadata counts match actual records
- Active records must have active parents

## Scaffolding Village Files

```bash
go run ./cmd/cli scaffold villages --provinces 11,12,32 --path data/datasets
```
