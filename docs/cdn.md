# CDN Distribution

WilayahID distributes static JSON datasets via CDN for offline-first clients that prefer direct file downloads over API calls.

## Build CDN Bundle

```bash
make cdn-build
```

Output: `dist/cdn/` containing:

```
dist/cdn/
├── manifest.json      # version + SHA256 checksums
├── metadata.json
├── provinces.json
├── regencies.json
├── districts.json
├── villages/
├── releases/
└── migrations/
```

## Local CDN Server

```bash
make cdn-build
make cdn-serve
```

Dataset available at `http://localhost:8080/` (nginx profile).

Example:

```bash
curl http://localhost:8080/manifest.json
curl http://localhost:8080/provinces.json
curl http://localhost:8080/villages/11.json
```

## Manifest Format

```json
{
  "version": "2026.1",
  "generated_at": "2026-06-25T10:00:00+00:00",
  "base_url": "https://cdn.wilayah.id",
  "files": [
    {
      "path": "provinces.json",
      "sha256": "...",
      "size": 1234
    }
  ]
}
```

Use `sha256` to verify dataset integrity after download.

## Production

1. Run `make cdn-build` in CI on each release
2. Upload `dist/cdn/` to object storage (S3, GCS, Cloudflare R2)
3. Serve via CDN with `Cache-Control` headers
4. Update `base_url` in manifest to production CDN URL

## Integration with SDKs

SDKs can use API mode for live queries. For offline/bulk use:

1. Download manifest from CDN
2. Fetch required JSON files
3. Use Go SDK JSON mode: `wilayah.New(wilayah.WithJSONDriver("./downloaded-dataset"))`
