import { WilayahError } from './errors.js';

function inferType(id) {
  switch (id.length) {
    case 2: return 'province';
    case 4: return 'regency';
    case 6: return 'district';
    case 10: return 'village';
    default: throw new WilayahError(`invalid wilayah id: ${id}`);
  }
}

export class WilayahService {
  constructor(driver) {
    this.driver = driver;
  }

  provinces() { return this.driver.provinces(); }
  regencies(id) { return this.driver.regencies(id); }
  districts(id) { return this.driver.districts(id); }
  villages(id) { return this.driver.villages(id); }
  version() { return this.driver.version(); }
  search(q, opts) { return this.driver.search(q, opts); }

  async tree(id = '', depth = 1) {
    if (depth <= 0) depth = 1;
    if (!id) {
      const provinces = await this.driver.provinces();
      const nodes = [];
      for (const p of provinces) {
        const node = { id: p.id, type: 'province', code: p.code, name: p.name };
        if (depth > 1) node.children = await this.#provinceChildren(p, depth - 1);
        nodes.push(node);
      }
      return nodes;
    }
    return [await this.#buildNode(id, inferType(id), depth)];
  }

  async ancestors(id) {
    const type = inferType(id);
    if (type === 'province') {
      const p = (await this.driver.provinces()).find((x) => x.id === id);
      if (!p) throw new WilayahError(`province not found: ${id}`);
      return { id: p.id, type: 'province', code: p.code, name: p.name, ancestors: [] };
    }
    if (type === 'regency') {
      const [r, ancestors] = await this.#findRegency(id);
      return { id: r.id, type: 'regency', code: r.code, name: r.name, ancestors };
    }
    if (type === 'district') {
      const [d, ancestors] = await this.#findDistrict(id);
      return { id: d.id, type: 'district', code: d.code, name: d.name, ancestors };
    }
    const [v, ancestors] = await this.#findVillage(id);
    return { id: v.id, type: 'village', code: v.code, name: v.name, ancestors };
  }

  async #provinceChildren(province, depth) {
    const children = [];
    for (const r of await this.driver.regencies(province.id)) {
      const node = { id: r.id, type: 'regency', code: r.code, name: r.name };
      if (depth > 1) node.children = await this.#regencyChildren(r, depth - 1);
      children.push(node);
    }
    return children;
  }

  async #regencyChildren(regency, depth) {
    const children = [];
    for (const d of await this.driver.districts(regency.id)) {
      const node = { id: d.id, type: 'district', code: d.code, name: d.name };
      if (depth > 1) node.children = await this.#districtChildren(d);
      children.push(node);
    }
    return children;
  }

  async #districtChildren(district) {
    return (await this.driver.villages(district.id)).map((v) => ({
      id: v.id, type: 'village', code: v.code, name: v.name,
    }));
  }

  async #buildNode(id, type, depth) {
    if (type === 'province') {
      const p = (await this.driver.provinces()).find((x) => x.id === id);
      if (!p) throw new WilayahError(`province not found: ${id}`);
      const node = { id: p.id, type: 'province', code: p.code, name: p.name };
      if (depth > 1) node.children = await this.#provinceChildren(p, depth - 1);
      return node;
    }
    if (type === 'regency') {
      const [r] = await this.#findRegency(id);
      const node = { id: r.id, type: 'regency', code: r.code, name: r.name };
      if (depth > 1) node.children = await this.#regencyChildren(r, depth - 1);
      return node;
    }
    if (type === 'district') {
      const [d] = await this.#findDistrict(id);
      const node = { id: d.id, type: 'district', code: d.code, name: d.name };
      if (depth > 1) node.children = await this.#districtChildren(d);
      return node;
    }
    const [v] = await this.#findVillage(id);
    return { id: v.id, type: 'village', code: v.code, name: v.name };
  }

  async #findRegency(id) {
    for (const p of await this.driver.provinces()) {
      for (const r of await this.driver.regencies(p.id)) {
        if (r.id === id) return [r, [{ type: 'province', id: p.id, code: p.code, name: p.name }]];
      }
    }
    throw new WilayahError(`regency not found: ${id}`);
  }

  async #findDistrict(id) {
    for (const p of await this.driver.provinces()) {
      for (const r of await this.driver.regencies(p.id)) {
        for (const d of await this.driver.districts(r.id)) {
          if (d.id === id) {
            return [d, [
              { type: 'province', id: p.id, code: p.code, name: p.name },
              { type: 'regency', id: r.id, code: r.code, name: r.name },
            ]];
          }
        }
      }
    }
    throw new WilayahError(`district not found: ${id}`);
  }

  async #findVillage(id) {
    for (const p of await this.driver.provinces()) {
      for (const r of await this.driver.regencies(p.id)) {
        for (const d of await this.driver.districts(r.id)) {
          for (const v of await this.driver.villages(d.id)) {
            if (v.id === id) {
              return [v, [
                { type: 'province', id: p.id, code: p.code, name: p.name },
                { type: 'regency', id: r.id, code: r.code, name: r.name },
                { type: 'district', id: d.id, code: d.code, name: d.name },
              ]];
            }
          }
        }
      }
    }
    throw new WilayahError(`village not found: ${id}`);
  }
}
