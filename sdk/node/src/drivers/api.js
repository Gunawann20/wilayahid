import { WilayahError } from '../errors.js';

export class ApiDriver {
  constructor(baseUrl, options = {}) {
    this.baseUrl = baseUrl.replace(/\/+$/, '');
    this.timeout = options.timeout ?? 30000;
    this.fetchImpl = options.fetch ?? globalThis.fetch;
    if (!this.baseUrl) throw new WilayahError('baseUrl is required');
  }

  async provinces() { return this.#get('/provinces'); }
  async regencies(provinceId) { return this.#get(`/provinces/${encodeURIComponent(provinceId)}/regencies`); }
  async districts(regencyId) { return this.#get(`/regencies/${encodeURIComponent(regencyId)}/districts`); }
  async villages(districtId) { return this.#get(`/districts/${encodeURIComponent(districtId)}/villages`); }
  async version() { return this.#get('/version'); }
  async search(query, { limit = 20, offset = 0 } = {}) {
    const params = new URLSearchParams({ q: query, limit: String(limit), offset: String(offset) });
    return this.#get(`/search?${params}`);
  }
  async tree(id = '', depth = 1) {
    const params = new URLSearchParams({ depth: String(depth) });
    if (id) params.set('id', id);
    return this.#get(`/tree?${params}`);
  }
  async ancestors(id) {
    const params = new URLSearchParams({ id });
    return this.#get(`/ancestors?${params}`);
  }

  async #get(path) {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), this.timeout);
    try {
      const response = await this.fetchImpl(`${this.baseUrl}${path}`, {
        method: 'GET', headers: { Accept: 'application/json' }, signal: controller.signal,
      });
      const body = await response.json();
      if (!response.ok) {
        throw new WilayahError(body?.error?.message ?? `HTTP ${response.status}`, body?.error?.code ?? 'api_error', response.status);
      }
      return body;
    } finally {
      clearTimeout(timer);
    }
  }
}
