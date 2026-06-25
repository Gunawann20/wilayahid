from __future__ import annotations

import json
from pathlib import Path
from typing import Any


class DatasetLoader:
    def __init__(self, dataset_path: str) -> None:
        self.path = Path(dataset_path)
        self._village_cache: dict[str, list[dict[str, Any]]] = {}
        self.provinces = self._read_json("provinces.json")
        self.regencies = self._read_json("regencies.json")
        self.districts = self._read_json("districts.json")
        self.metadata = self._read_object("metadata.json")

    def villages_for_province(self, province_code: str) -> list[dict[str, Any]]:
        if province_code in self._village_cache:
            return self._village_cache[province_code]
        file = self.path / "villages" / f"{province_code}.json"
        if not file.exists():
            self._village_cache[province_code] = []
            return []
        data = json.loads(file.read_text(encoding="utf-8"))
        self._village_cache[province_code] = data
        return data

    def all_villages(self) -> list[dict[str, Any]]:
        codes = {p["code"] for p in self.provinces}
        village_dir = self.path / "villages"
        if village_dir.exists():
            for entry in village_dir.glob("*.json"):
                codes.add(entry.stem)
        all_villages: list[dict[str, Any]] = []
        for code in codes:
            all_villages.extend(self.villages_for_province(code))
        return all_villages

    def _read_json(self, filename: str) -> list[dict[str, Any]]:
        return json.loads((self.path / filename).read_text(encoding="utf-8"))

    def _read_object(self, filename: str) -> dict[str, Any]:
        return json.loads((self.path / filename).read_text(encoding="utf-8"))
