from __future__ import annotations

from typing import Any

from wilayah.errors import WilayahError
from wilayah.drivers import Driver


def infer_entity_type(id: str) -> str:
    match len(id):
        case 2:
            return "province"
        case 4:
            return "regency"
        case 6:
            return "district"
        case 10:
            return "village"
        case _:
            raise WilayahError(f"invalid wilayah id: {id}")


class WilayahService:
    def __init__(self, driver: Driver) -> None:
        self.driver = driver

    def provinces(self) -> list[dict[str, Any]]:
        return self.driver.provinces()

    def regencies(self, province_id: str) -> list[dict[str, Any]]:
        return self.driver.regencies(province_id)

    def districts(self, regency_id: str) -> list[dict[str, Any]]:
        return self.driver.districts(regency_id)

    def villages(self, district_id: str) -> list[dict[str, Any]]:
        return self.driver.villages(district_id)

    def version(self) -> dict[str, Any]:
        return self.driver.version()

    def search(self, query: str, limit: int = 20, offset: int = 0) -> list[dict[str, Any]]:
        return self.driver.search(query, limit, offset)

    def tree(self, id: str | None = None, depth: int = 1) -> list[dict[str, Any]]:
        if depth <= 0:
            depth = 1
        if not id:
            nodes = []
            for province in self.driver.provinces():
                node = {"id": province["id"], "type": "province", "code": province["code"], "name": province["name"]}
                if depth > 1:
                    node["children"] = self._province_children(province, depth - 1)
                nodes.append(node)
            return nodes
        return [self._build_node(id, infer_entity_type(id), depth)]

    def ancestors(self, id: str) -> dict[str, Any]:
        entity_type = infer_entity_type(id)
        if entity_type == "province":
            for province in self.driver.provinces():
                if province["id"] == id:
                    return {"id": province["id"], "type": "province", "code": province["code"], "name": province["name"], "ancestors": []}
            raise WilayahError(f"province not found: {id}")
        if entity_type == "regency":
            regency, ancestors = self._find_regency(id)
            return {"id": regency["id"], "type": "regency", "code": regency["code"], "name": regency["name"], "ancestors": ancestors}
        if entity_type == "district":
            district, ancestors = self._find_district(id)
            return {"id": district["id"], "type": "district", "code": district["code"], "name": district["name"], "ancestors": ancestors}
        village, ancestors = self._find_village(id)
        return {"id": village["id"], "type": "village", "code": village["code"], "name": village["name"], "ancestors": ancestors}

    def _province_children(self, province: dict[str, Any], depth: int) -> list[dict[str, Any]]:
        children = []
        for regency in self.driver.regencies(province["id"]):
            node = {"id": regency["id"], "type": "regency", "code": regency["code"], "name": regency["name"]}
            if depth > 1:
                node["children"] = self._regency_children(regency, depth - 1)
            children.append(node)
        return children

    def _regency_children(self, regency: dict[str, Any], depth: int) -> list[dict[str, Any]]:
        children = []
        for district in self.driver.districts(regency["id"]):
            node = {"id": district["id"], "type": "district", "code": district["code"], "name": district["name"]}
            if depth > 1:
                node["children"] = self._district_children(district)
            children.append(node)
        return children

    def _district_children(self, district: dict[str, Any]) -> list[dict[str, Any]]:
        return [
            {"id": v["id"], "type": "village", "code": v["code"], "name": v["name"]}
            for v in self.driver.villages(district["id"])
        ]

    def _build_node(self, id: str, entity_type: str, depth: int) -> dict[str, Any]:
        if entity_type == "province":
            for province in self.driver.provinces():
                if province["id"] == id:
                    node = {"id": province["id"], "type": "province", "code": province["code"], "name": province["name"]}
                    if depth > 1:
                        node["children"] = self._province_children(province, depth - 1)
                    return node
            raise WilayahError(f"province not found: {id}")
        if entity_type == "regency":
            regency, _ = self._find_regency(id)
            node = {"id": regency["id"], "type": "regency", "code": regency["code"], "name": regency["name"]}
            if depth > 1:
                node["children"] = self._regency_children(regency, depth - 1)
            return node
        if entity_type == "district":
            district, _ = self._find_district(id)
            node = {"id": district["id"], "type": "district", "code": district["code"], "name": district["name"]}
            if depth > 1:
                node["children"] = self._district_children(district)
            return node
        village, _ = self._find_village(id)
        return {"id": village["id"], "type": "village", "code": village["code"], "name": village["name"]}

    def _find_regency(self, id: str) -> tuple[dict[str, Any], list[dict[str, Any]]]:
        for province in self.driver.provinces():
            for regency in self.driver.regencies(province["id"]):
                if regency["id"] == id:
                    return regency, [{"type": "province", "id": province["id"], "code": province["code"], "name": province["name"]}]
        raise WilayahError(f"regency not found: {id}")

    def _find_district(self, id: str) -> tuple[dict[str, Any], list[dict[str, Any]]]:
        for province in self.driver.provinces():
            for regency in self.driver.regencies(province["id"]):
                for district in self.driver.districts(regency["id"]):
                    if district["id"] == id:
                        return district, [
                            {"type": "province", "id": province["id"], "code": province["code"], "name": province["name"]},
                            {"type": "regency", "id": regency["id"], "code": regency["code"], "name": regency["name"]},
                        ]
        raise WilayahError(f"district not found: {id}")

    def _find_village(self, id: str) -> tuple[dict[str, Any], list[dict[str, Any]]]:
        for province in self.driver.provinces():
            for regency in self.driver.regencies(province["id"]):
                for district in self.driver.districts(regency["id"]):
                    for village in self.driver.villages(district["id"]):
                        if village["id"] == id:
                            return village, [
                                {"type": "province", "id": province["id"], "code": province["code"], "name": province["name"]},
                                {"type": "regency", "id": regency["id"], "code": regency["code"], "name": regency["name"]},
                                {"type": "district", "id": district["id"], "code": district["code"], "name": district["name"]},
                            ]
        raise WilayahError(f"village not found: {id}")
