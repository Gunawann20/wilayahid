import { searchInMemory } from '../support/search.js';
import { WilayahError } from '../errors.js';

function parseDsn(dsn) {
  if (dsn.startsWith('postgres://') || dsn.startsWith('postgresql://')) {
    const url = new URL(dsn);
    return {
      host: url.hostname,
      port: Number(url.port || 5432),
      database: url.pathname.replace(/^\//, ''),
      user: url.username,
      password: url.password,
    };
  }
  throw new WilayahError('database mode requires postgres:// DSN');
}

export class DatabaseDriver {
  constructor(dsn) {
    this.config = parseDsn(dsn);
    this.pool = null;
  }

  async #client() {
    if (!this.pool) {
      const pg = await import('pg');
      this.pool = new pg.default.Pool(this.config);
    }
    return this.pool;
  }

  async provinces() {
    const pool = await this.#client();
    const { rows } = await pool.query('SELECT id, code, name, aliases, is_active, effective_from, effective_until FROM provinces ORDER BY code');
    return rows.map((r) => ({ ...r, aliases: typeof r.aliases === 'string' ? JSON.parse(r.aliases) : r.aliases ?? [] }));
  }

  async regencies(provinceId) {
    const pool = await this.#client();
    const { rows } = await pool.query('SELECT id, province_id, code, name, is_active FROM regencies WHERE province_id = $1 ORDER BY code', [provinceId]);
    return rows;
  }

  async districts(regencyId) {
    const pool = await this.#client();
    const { rows } = await pool.query('SELECT id, regency_id, code, name, is_active FROM districts WHERE regency_id = $1 ORDER BY code', [regencyId]);
    return rows;
  }

  async villages(districtId) {
    const pool = await this.#client();
    const { rows } = await pool.query('SELECT id, district_id, code, name, is_active FROM villages WHERE district_id = $1 ORDER BY code', [districtId]);
    return rows;
  }

  async version() {
    const pool = await this.#client();
    const count = async (table) => (await pool.query(`SELECT COUNT(*)::int AS c FROM ${table}`)).rows[0].c;
    return {
      version: 'database', source: 'postgresql', release_date: '',
      total_provinces: await count('provinces'),
      total_regencies: await count('regencies'),
      total_districts: await count('districts'),
      total_villages: await count('villages'),
    };
  }

  async search(query, { limit = 20, offset = 0 } = {}) {
    const pool = await this.#client();
    const [provinces, regencies, districts, villages] = await Promise.all([
      this.provinces(),
      pool.query('SELECT id, province_id, code, name, is_active FROM regencies').then((r) => r.rows),
      pool.query('SELECT id, regency_id, code, name, is_active FROM districts').then((r) => r.rows),
      pool.query('SELECT id, district_id, code, name, is_active FROM villages').then((r) => r.rows),
    ]);
    return searchInMemory(provinces, regencies, districts, villages, query, limit, offset);
  }
}
