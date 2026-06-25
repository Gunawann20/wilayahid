from __future__ import annotations

import json
import urllib.error
import urllib.parse
import urllib.request
from typing import Any, Protocol

from wilayah.errors import WilayahError


class Driver(Protocol):
    def provinces(self) -> list[dict[str, Any]]: ...
    def regencies(self, province_id: str) -> list[dict[str, Any]]: ...
    def districts(self, regency_id: str) -> list[dict[str, Any]]: ...
    def villages(self, district_id: str) -> list[dict[str, Any]]: ...
    def version(self) -> dict[str, Any]: ...
    def search(self, query: str, limit: int = 20, offset: int = 0) -> list[dict[str, Any]]: ...


class ApiDriver:
    def __init__(self, base_url: str, timeout: int = 30) -> None:
        self.base_url = base_url.rstrip("/")
        self.timeout = timeout
        if not self.base_url:
            raise WilayahError("base_url is required")

    def provinces(self) -> list[dict[str, Any]]:
        return self._get("/provinces")

    def regencies(self, province_id: str) -> list[dict[str, Any]]:
        return self._get(f"/provinces/{urllib.parse.quote(province_id, safe='')}/regencies")

    def districts(self, regency_id: str) -> list[dict[str, Any]]:
        return self._get(f"/regencies/{urllib.parse.quote(regency_id, safe='')}/districts")

    def villages(self, district_id: str) -> list[dict[str, Any]]:
        return self._get(f"/districts/{urllib.parse.quote(district_id, safe='')}/villages")

    def version(self) -> dict[str, Any]:
        return self._get("/version")

    def search(self, query: str, limit: int = 20, offset: int = 0) -> list[dict[str, Any]]:
        params = urllib.parse.urlencode({"q": query, "limit": limit, "offset": offset})
        return self._get(f"/search?{params}")

    def tree(self, id: str | None = None, depth: int = 1) -> list[dict[str, Any]]:
        params: dict[str, Any] = {"depth": depth}
        if id:
            params["id"] = id
        return self._get(f"/tree?{urllib.parse.urlencode(params)}")

    def ancestors(self, id: str) -> dict[str, Any]:
        return self._get(f"/ancestors?{urllib.parse.urlencode({'id': id})}")

    def _get(self, path: str) -> Any:
        url = f"{self.base_url}{path}"
        request = urllib.request.Request(url, headers={"Accept": "application/json"})
        try:
            with urllib.request.urlopen(request, timeout=self.timeout) as response:
                return json.loads(response.read().decode("utf-8"))
        except urllib.error.HTTPError as exc:
            body = exc.read().decode("utf-8")
            try:
                payload = json.loads(body)
                message = payload.get("error", {}).get("message", body)
                code = payload.get("error", {}).get("code", "api_error")
            except json.JSONDecodeError:
                message = body or f"HTTP {exc.code}"
                code = "api_error"
            raise WilayahError(message, code, exc.code) from exc
        except urllib.error.URLError as exc:
            raise WilayahError(str(exc.reason)) from exc


class JsonDriver:
    def __init__(self, dataset_path: str) -> None:
        from wilayah.dataset import DatasetLoader

        self.dataset = DatasetLoader(dataset_path)

    def provinces(self) -> list[dict[str, Any]]:
        return self.dataset.provinces

    def regencies(self, province_id: str) -> list[dict[str, Any]]:
        return [r for r in self.dataset.regencies if r["province_id"] == province_id]

    def districts(self, regency_id: str) -> list[dict[str, Any]]:
        return [d for d in self.dataset.districts if d["regency_id"] == regency_id]

    def villages(self, district_id: str) -> list[dict[str, Any]]:
        district = next((d for d in self.dataset.districts if d["id"] == district_id), None)
        if district is None:
            raise WilayahError(f"district not found: {district_id}")
        regency = next((r for r in self.dataset.regencies if r["id"] == district["regency_id"]), None)
        if regency is None:
            raise WilayahError(f"regency not found: {district['regency_id']}")
        province = next((p for p in self.dataset.provinces if p["id"] == regency["province_id"]), None)
        if province is None:
            raise WilayahError(f"province not found: {regency['province_id']}")
        return [v for v in self.dataset.villages_for_province(province["code"]) if v["district_id"] == district_id]

    def version(self) -> dict[str, Any]:
        return self.dataset.metadata

    def search(self, query: str, limit: int = 20, offset: int = 0) -> list[dict[str, Any]]:
        from wilayah.search import search_in_memory

        return search_in_memory(
            self.dataset.provinces,
            self.dataset.regencies,
            self.dataset.districts,
            self.dataset.all_villages(),
            query,
            limit,
            offset,
        )


class DatabaseDriver:
    def __init__(self, dsn: str) -> None:
        try:
            import psycopg
        except ImportError as exc:
            raise WilayahError("database mode requires psycopg: pip install psycopg[binary]") from exc

        self.conn = psycopg.connect(dsn)

    def provinces(self) -> list[dict[str, Any]]:
        with self.conn.cursor() as cur:
            cur.execute("SELECT id, code, name, aliases, is_active, effective_from, effective_until FROM provinces ORDER BY code")
            rows = cur.fetchall()
        result = []
        for row in rows:
            aliases = row[3]
            if isinstance(aliases, str):
                aliases = json.loads(aliases)
            result.append({
                "id": row[0], "code": row[1], "name": row[2], "aliases": aliases or [],
                "is_active": row[4], "effective_from": row[5], "effective_until": row[6],
            })
        return result

    def regencies(self, province_id: str) -> list[dict[str, Any]]:
        with self.conn.cursor() as cur:
            cur.execute(
                "SELECT id, province_id, code, name, is_active FROM regencies WHERE province_id = %s ORDER BY code",
                (province_id,),
            )
            return [self._row_regency(r) for r in cur.fetchall()]

    def districts(self, regency_id: str) -> list[dict[str, Any]]:
        with self.conn.cursor() as cur:
            cur.execute(
                "SELECT id, regency_id, code, name, is_active FROM districts WHERE regency_id = %s ORDER BY code",
                (regency_id,),
            )
            return [self._row_district(r) for r in cur.fetchall()]

    def villages(self, district_id: str) -> list[dict[str, Any]]:
        with self.conn.cursor() as cur:
            cur.execute(
                "SELECT id, district_id, code, name, is_active FROM villages WHERE district_id = %s ORDER BY code",
                (district_id,),
            )
            return [self._row_village(r) for r in cur.fetchall()]

    def version(self) -> dict[str, Any]:
        return {
            "version": "database",
            "source": "postgresql",
            "release_date": "",
            "total_provinces": self._count("provinces"),
            "total_regencies": self._count("regencies"),
            "total_districts": self._count("districts"),
            "total_villages": self._count("villages"),
        }

    def search(self, query: str, limit: int = 20, offset: int = 0) -> list[dict[str, Any]]:
        from wilayah.search import search_in_memory

        with self.conn.cursor() as cur:
            cur.execute("SELECT id, province_id, code, name, is_active FROM regencies")
            regencies = [self._row_regency(r) for r in cur.fetchall()]
            cur.execute("SELECT id, regency_id, code, name, is_active FROM districts")
            districts = [self._row_district(r) for r in cur.fetchall()]
            cur.execute("SELECT id, district_id, code, name, is_active FROM villages")
            villages = [self._row_village(r) for r in cur.fetchall()]
        return search_in_memory(self.provinces(), regencies, districts, villages, query, limit, offset)

    def _count(self, table: str) -> int:
        with self.conn.cursor() as cur:
            cur.execute(f"SELECT COUNT(*) FROM {table}")
            return int(cur.fetchone()[0])

    @staticmethod
    def _row_regency(row: tuple[Any, ...]) -> dict[str, Any]:
        return {"id": row[0], "province_id": row[1], "code": row[2], "name": row[3], "is_active": row[4]}

    @staticmethod
    def _row_district(row: tuple[Any, ...]) -> dict[str, Any]:
        return {"id": row[0], "regency_id": row[1], "code": row[2], "name": row[3], "is_active": row[4]}

    @staticmethod
    def _row_village(row: tuple[Any, ...]) -> dict[str, Any]:
        return {"id": row[0], "district_id": row[1], "code": row[2], "name": row[3], "is_active": row[4]}
