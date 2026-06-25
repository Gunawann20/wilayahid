import { WilayahError } from './errors.js';
import { ApiDriver } from './drivers/api.js';
import { JsonDriver } from './drivers/json.js';
import { DatabaseDriver } from './drivers/database.js';
import { WilayahService } from './service.js';

export { WilayahError };

export class Wilayah {
  constructor(driver, { apiDriver = null } = {}) {
    this.service = new WilayahService(driver);
    this.apiDriver = apiDriver;
  }

  static api(baseUrl, options = {}) {
    const driver = new ApiDriver(baseUrl, options);
    return new Wilayah(driver, { apiDriver: driver });
  }

  static json(datasetPath) {
    return new Wilayah(new JsonDriver(datasetPath));
  }

  static database(dsn) {
    return new Wilayah(new DatabaseDriver(dsn));
  }

  provinces() { return this.service.provinces(); }
  regencies(id) { return this.service.regencies(id); }
  districts(id) { return this.service.districts(id); }
  villages(id) { return this.service.villages(id); }
  version() { return this.service.version(); }
  search(query, opts) { return this.service.search(query, opts); }

  tree(id = '', depth = 1) {
    if (this.apiDriver) return this.apiDriver.tree(id, depth);
    return this.service.tree(id, depth);
  }

  ancestors(id) {
    if (this.apiDriver) return this.apiDriver.ancestors(id);
    return this.service.ancestors(id);
  }
}

export default Wilayah;
