# WilayahID Node.js SDK

Node.js client with **JSON**, **Database**, and **API** installation modes.

## Installation

```bash
npm install @wilayahid/wilayah
```

Database mode requires optional dependency `pg` (installed automatically).

## Usage

### JSON mode

```javascript
import { Wilayah } from '@wilayahid/wilayah';

const client = Wilayah.json('data/datasets');
const provinces = await client.provinces();
```

### Database mode

```javascript
const client = Wilayah.database('postgres://wilayahid:wilayahid@localhost:5432/wilayahid');
const regencies = await client.regencies('11');
```

### API mode

```javascript
const client = Wilayah.api('http://localhost:3000/v1');
const results = await client.search('aceh');
```

## Methods

| Method | Description |
|--------|-------------|
| `provinces()` | List all provinces |
| `regencies(provinceId)` | Regencies in a province |
| `districts(regencyId)` | Districts in a regency |
| `villages(districtId)` | Villages in a district |
| `search(query, { limit, offset })` | Search by name/alias/code |
| `version()` | Dataset metadata |
| `tree(id, depth)` | Administrative tree |
| `ancestors(id)` | Ancestor chain |
