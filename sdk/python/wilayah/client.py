from __future__ import annotations

from typing import Any

from wilayah.drivers import ApiDriver, DatabaseDriver, Driver, JsonDriver
from wilayah.errors import WilayahError
from wilayah.service import WilayahService


class Wilayah:
    def __init__(self, driver: Driver, *, api_driver: ApiDriver | None = None) -> None:
        self._service = WilayahService(driver)
        self._api_driver = api_driver

    @classmethod
    def api(cls, base_url: str, timeout: int = 30) -> Wilayah:
        driver = ApiDriver(base_url, timeout=timeout)
        return cls(driver, api_driver=driver)

    @classmethod
    def json(cls, dataset_path: str) -> Wilayah:
        return cls(JsonDriver(dataset_path))

    @classmethod
    def database(cls, dsn: str) -> Wilayah:
        return cls(DatabaseDriver(dsn))

    def provinces(self) -> list[dict[str, Any]]:
        return self._service.provinces()

    def regencies(self, province_id: str) -> list[dict[str, Any]]:
        return self._service.regencies(province_id)

    def districts(self, regency_id: str) -> list[dict[str, Any]]:
        return self._service.districts(regency_id)

    def villages(self, district_id: str) -> list[dict[str, Any]]:
        return self._service.villages(district_id)

    def version(self) -> dict[str, Any]:
        return self._service.version()

    def search(self, query: str, limit: int = 20, offset: int = 0) -> list[dict[str, Any]]:
        return self._service.search(query, limit, offset)

    def tree(self, id: str | None = None, depth: int = 1) -> list[dict[str, Any]]:
        if self._api_driver is not None:
            return self._api_driver.tree(id, depth)
        return self._service.tree(id, depth)

    def ancestors(self, id: str) -> dict[str, Any]:
        if self._api_driver is not None:
            return self._api_driver.ancestors(id)
        return self._service.ancestors(id)
