import { DatasetLoader } from '../dataset/loader.js';
import { searchInMemory } from '../support/search.js';
import { WilayahError } from '../errors.js';

export class JsonDriver {
  constructor(datasetPath) {
    this.dataset = new DatasetLoader(datasetPath);
  }

  async provinces() { return this.dataset.provinces; }
  async regencies(provinceId) { return this.dataset.regencies.filter((r) => r.province_id === provinceId); }
  async districts(regencyId) { return this.dataset.districts.filter((d) => d.regency_id === regencyId); }

  async villages(districtId) {
    const district = this.dataset.districts.find((d) => d.id === districtId);
    if (!district) throw new WilayahError(`district not found: ${districtId}`);
    const regency = this.dataset.regencies.find((r) => r.id === district.regency_id);
    if (!regency) throw new WilayahError(`regency not found: ${district.regency_id}`);
    const province = this.dataset.provinces.find((p) => p.id === regency.province_id);
    if (!province) throw new WilayahError(`province not found: ${regency.province_id}`);
    return this.dataset.villagesForProvince(province.code).filter((v) => v.district_id === districtId);
  }

  async version() { return this.dataset.metadata; }

  async search(query, { limit = 20, offset = 0 } = {}) {
    return searchInMemory(
      this.dataset.provinces,
      this.dataset.regencies,
      this.dataset.districts,
      this.dataset.allVillages(),
      query,
      limit,
      offset,
    );
  }
}
