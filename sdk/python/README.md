# WilayahID Python SDK

Python client with **JSON**, **Database**, and **API** installation modes.

## Installation

```bash
pip install wilayahid
pip install "wilayahid[database]"  # for PostgreSQL mode
```

## Usage

### JSON mode

```python
from wilayah import Wilayah

client = Wilayah.json("data/datasets")
provinces = client.provinces()
```

### Database mode

```python
client = Wilayah.database("postgres://wilayahid:wilayahid@localhost:5432/wilayahid")
regencies = client.regencies("11")
```

### API mode

```python
client = Wilayah.api("http://localhost:3000/v1")
results = client.search("aceh")
```

## Methods

| Method | Description |
|--------|-------------|
| `provinces()` | List all provinces |
| `regencies(province_id)` | Regencies in a province |
| `districts(regency_id)` | Districts in a regency |
| `villages(district_id)` | Villages in a district |
| `search(query, limit, offset)` | Search by name/alias/code |
| `version()` | Dataset metadata |
| `tree(id, depth)` | Administrative tree |
| `ancestors(id)` | Ancestor chain |
