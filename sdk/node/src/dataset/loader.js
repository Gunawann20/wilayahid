import fs from 'node:fs';
import path from 'node:path';

export class DatasetLoader {
  constructor(datasetPath) {
    this.path = datasetPath;
    this.villageCache = new Map();
    this.provinces = this.#readJson('provinces.json');
    this.regencies = this.#readJson('regencies.json');
    this.districts = this.#readJson('districts.json');
    this.metadata = this.#readObject('metadata.json');
  }

  villagesForProvince(provinceCode) {
    if (this.villageCache.has(provinceCode)) {
      return this.villageCache.get(provinceCode);
    }
    const file = path.join(this.path, 'villages', `${provinceCode}.json`);
    if (!fs.existsSync(file)) {
      this.villageCache.set(provinceCode, []);
      return [];
    }
    const data = JSON.parse(fs.readFileSync(file, 'utf8'));
    this.villageCache.set(provinceCode, data);
    return data;
  }

  allVillages() {
    const codes = new Set(this.provinces.map((p) => p.code));
    const villageDir = path.join(this.path, 'villages');
    if (fs.existsSync(villageDir)) {
      for (const entry of fs.readdirSync(villageDir)) {
        if (entry.endsWith('.json')) codes.add(entry.slice(0, -5));
      }
    }
    const all = [];
    for (const code of codes) {
      all.push(...this.villagesForProvince(code));
    }
    return all;
  }

  #readJson(filename) {
    return JSON.parse(fs.readFileSync(path.join(this.path, filename), 'utf8'));
  }

  #readObject(filename) {
    return this.#readJson(filename);
  }
}
