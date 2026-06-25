import unittest
from pathlib import Path

from wilayah import Wilayah, WilayahError


class ClientTest(unittest.TestCase):
    @property
    def fixture(self) -> str:
        return str(Path(__file__).resolve().parents[3] / "internal" / "validator" / "testdata")

    def test_api_requires_base_url(self) -> None:
        with self.assertRaises(WilayahError):
            Wilayah.api("")

    def test_json_provinces(self) -> None:
        client = Wilayah.json(self.fixture)
        provinces = client.provinces()
        self.assertEqual(len(provinces), 1)
        self.assertEqual(provinces[0]["id"], "32")

    def test_json_search(self) -> None:
        client = Wilayah.json(self.fixture)
        results = client.search("jabar")
        self.assertGreater(len(results), 0)

    def test_json_tree(self) -> None:
        client = Wilayah.json(self.fixture)
        tree = client.tree(id="32", depth=2)
        self.assertEqual(len(tree), 1)
        self.assertEqual(tree[0]["type"], "province")

    def test_json_ancestors(self) -> None:
        client = Wilayah.json(self.fixture)
        chain = client.ancestors("3201011001")
        self.assertEqual(chain["type"], "village")
        self.assertEqual(len(chain["ancestors"]), 3)


if __name__ == "__main__":
    unittest.main()
