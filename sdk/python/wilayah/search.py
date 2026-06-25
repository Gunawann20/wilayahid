from __future__ import annotations

from typing import Any


def search_in_memory(
    provinces: list[dict[str, Any]],
    regencies: list[dict[str, Any]],
    districts: list[dict[str, Any]],
    villages: list[dict[str, Any]],
    query: str,
    limit: int = 20,
    offset: int = 0,
) -> list[dict[str, Any]]:
    q = query.strip().lower()
    if not q:
        return []

    province_by_id = {p["id"]: p for p in provinces}
    regency_by_id = {r["id"]: r for r in regencies}
    district_by_id = {d["id"]: d for d in districts}

    def match_simple(item: dict[str, Any]) -> bool:
        return q in item["name"].lower() or q in item["code"].lower()

    def regency_path(r: dict[str, Any]) -> str:
        p = province_by_id.get(r["province_id"])
        return f"{p['name']} > {r['name']}" if p else r["name"]

    def district_path(d: dict[str, Any]) -> str:
        r = regency_by_id.get(d["regency_id"])
        return f"{regency_path(r)} > {d['name']}" if r else d["name"]

    def village_path(v: dict[str, Any]) -> str:
        d = district_by_id.get(v["district_id"])
        return f"{district_path(d)} > {v['name']}" if d else v["name"]

    results: list[dict[str, Any]] = []
    for p in provinces:
        if match_simple(p) or any(q in a.lower() for a in p.get("aliases", [])):
            results.append({"type": "province", "id": p["id"], "code": p["code"], "name": p["name"], "path": p["name"]})
    for r in regencies:
        if match_simple(r):
            results.append({"type": "regency", "id": r["id"], "code": r["code"], "name": r["name"], "path": regency_path(r)})
    for d in districts:
        if match_simple(d):
            results.append({"type": "district", "id": d["id"], "code": d["code"], "name": d["name"], "path": district_path(d)})
    for v in villages:
        if match_simple(v):
            results.append({"type": "village", "id": v["id"], "code": v["code"], "name": v["name"], "path": village_path(v)})

    end = offset + (limit if limit > 0 else 20)
    return results[offset:end]
