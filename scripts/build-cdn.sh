#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SOURCE_DIR="${1:-$ROOT_DIR/data/datasets}"
OUTPUT_DIR="${2:-$ROOT_DIR/dist/cdn}"

if [[ ! -d "$SOURCE_DIR" ]]; then
  echo "source dataset not found: $SOURCE_DIR" >&2
  exit 1
fi

rm -rf "$OUTPUT_DIR"
mkdir -p "$OUTPUT_DIR/villages"

copy_file() {
  local src="$1"
  local dest="$2"
  cp "$src" "$dest"
}

copy_file "$SOURCE_DIR/provinces.json" "$OUTPUT_DIR/provinces.json"
copy_file "$SOURCE_DIR/regencies.json" "$OUTPUT_DIR/regencies.json"
copy_file "$SOURCE_DIR/districts.json" "$OUTPUT_DIR/districts.json"
copy_file "$SOURCE_DIR/metadata.json" "$OUTPUT_DIR/metadata.json"

if [[ -d "$SOURCE_DIR/villages" ]]; then
  cp -R "$SOURCE_DIR/villages/." "$OUTPUT_DIR/villages/"
fi

if [[ -d "$SOURCE_DIR/releases" ]]; then
  mkdir -p "$OUTPUT_DIR/releases"
  cp -R "$SOURCE_DIR/releases/." "$OUTPUT_DIR/releases/" 2>/dev/null || true
fi

if [[ -d "$SOURCE_DIR/migrations" ]]; then
  mkdir -p "$OUTPUT_DIR/migrations"
  cp -R "$SOURCE_DIR/migrations/." "$OUTPUT_DIR/migrations/" 2>/dev/null || true
fi

VERSION="$(python3 - <<'PY' "$SOURCE_DIR/metadata.json"
import json, sys
with open(sys.argv[1]) as f:
    print(json.load(f).get("version", "unknown"))
PY
)"

python3 - <<'PY' "$OUTPUT_DIR" "$VERSION"
import hashlib
import json
import os
import sys
from datetime import datetime, timezone

output_dir = sys.argv[1]
version = sys.argv[2]

files = []
for root, _, names in os.walk(output_dir):
    for name in sorted(names):
        if name == "manifest.json":
            continue
        path = os.path.join(root, name)
        rel = os.path.relpath(path, output_dir).replace("\\", "/")
        with open(path, "rb") as fh:
            digest = hashlib.sha256(fh.read()).hexdigest()
        stat = os.stat(path)
        files.append({
            "path": rel,
            "sha256": digest,
            "size": stat.st_size,
        })

manifest = {
    "version": version,
    "generated_at": datetime.now(timezone.utc).isoformat(),
    "base_url": "https://cdn.wilayah.id",
    "files": files,
}

manifest_path = os.path.join(output_dir, "manifest.json")
with open(manifest_path, "w", encoding="utf-8") as fh:
    json.dump(manifest, fh, indent=2)
    fh.write("\n")
PY

echo "CDN bundle written to $OUTPUT_DIR (version=$VERSION)"
