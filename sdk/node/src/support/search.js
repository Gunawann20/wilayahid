function matchSimple(item, query) {
  return item.name.toLowerCase().includes(query) || item.code.toLowerCase().includes(query);
}

function regencyPath(r, provinceById) {
  const p = provinceById[r.province_id];
  return p ? `${p.name} > ${r.name}` : r.name;
}

function districtPath(d, regencyById, provinceById) {
  const r = regencyById[d.regency_id];
  return r ? `${regencyPath(r, provinceById)} > ${d.name}` : d.name;
}

function villagePath(v, districtById, regencyById, provinceById) {
  const d = districtById[v.district_id];
  return d ? `${districtPath(d, regencyById, provinceById)} > ${v.name}` : v.name;
}

export function searchInMemory(provinces, regencies, districts, villages, query, limit = 20, offset = 0) {
  const q = query.trim().toLowerCase();
  if (!q) return [];

  const provinceById = Object.fromEntries(provinces.map((p) => [p.id, p]));
  const regencyById = Object.fromEntries(regencies.map((r) => [r.id, r]));
  const districtById = Object.fromEntries(districts.map((d) => [d.id, d]));

  const results = [];
  for (const p of provinces) {
    if (matchSimple(p, q) || (p.aliases ?? []).some((a) => a.toLowerCase().includes(q))) {
      results.push({ type: 'province', id: p.id, code: p.code, name: p.name, path: p.name });
    }
  }
  for (const r of regencies) {
    if (matchSimple(r, q)) results.push({ type: 'regency', id: r.id, code: r.code, name: r.name, path: regencyPath(r, provinceById) });
  }
  for (const d of districts) {
    if (matchSimple(d, q)) results.push({ type: 'district', id: d.id, code: d.code, name: d.name, path: districtPath(d, regencyById, provinceById) });
  }
  for (const v of villages) {
    if (matchSimple(v, q)) results.push({ type: 'village', id: v.id, code: v.code, name: v.name, path: villagePath(v, districtById, regencyById, provinceById) });
  }

  return results.slice(offset, offset + (limit > 0 ? limit : 20));
}
