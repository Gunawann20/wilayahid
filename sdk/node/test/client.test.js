import test from 'node:test';
import assert from 'node:assert/strict';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { Wilayah, WilayahError } from '../src/index.js';

const fixture = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../../internal/validator/testdata');

test('Wilayah.api requires baseUrl', () => {
  assert.throws(() => Wilayah.api(''), WilayahError);
});

test('Wilayah.json reads provinces', async () => {
  const client = Wilayah.json(fixture);
  const provinces = await client.provinces();
  assert.equal(provinces.length, 1);
  assert.equal(provinces[0].id, '32');
});

test('Wilayah.json search by alias', async () => {
  const client = Wilayah.json(fixture);
  const results = await client.search('jabar');
  assert.ok(results.length > 0);
});

test('Wilayah.json tree', async () => {
  const client = Wilayah.json(fixture);
  const tree = await client.tree('32', 2);
  assert.equal(tree.length, 1);
  assert.equal(tree[0].type, 'province');
});

test('Wilayah.json ancestors', async () => {
  const client = Wilayah.json(fixture);
  const chain = await client.ancestors('3201011001');
  assert.equal(chain.type, 'village');
  assert.equal(chain.ancestors.length, 3);
});
