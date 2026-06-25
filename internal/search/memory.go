package search

import (
	"strings"

	"wilayahid/internal/domain"
	"wilayahid/internal/drivers"
)

type InMemoryEngine struct {
	provinces []domain.Province
	regencies []domain.Regency
	districts []domain.District
	villages  []domain.Village

	provinceByID map[string]domain.Province
	regencyByID  map[string]domain.Regency
	districtByID map[string]domain.District
}

func NewInMemoryEngine(
	provinces []domain.Province,
	regencies []domain.Regency,
	districts []domain.District,
	villages []domain.Village,
) *InMemoryEngine {
	engine := &InMemoryEngine{
		provinces:    provinces,
		regencies:    regencies,
		districts:    districts,
		villages:     villages,
		provinceByID: make(map[string]domain.Province, len(provinces)),
		regencyByID:  make(map[string]domain.Regency, len(regencies)),
		districtByID: make(map[string]domain.District, len(districts)),
	}

	for _, p := range provinces {
		engine.provinceByID[p.ID] = p
	}
	for _, r := range regencies {
		engine.regencyByID[r.ID] = r
	}
	for _, d := range districts {
		engine.districtByID[d.ID] = d
	}

	return engine
}

func (e *InMemoryEngine) Search(query string, opts drivers.SearchOptions) []drivers.SearchResult {
	query = strings.TrimSpace(strings.ToLower(query))
	if query == "" {
		return nil
	}

	limit := opts.Limit
	if limit <= 0 {
		limit = 20
	}

	var results []drivers.SearchResult

	for _, p := range e.provinces {
		if matchProvince(p, query) {
			results = append(results, drivers.SearchResult{
				Type: "province",
				ID:   p.ID,
				Code: p.Code,
				Name: p.Name,
				Path: p.Name,
			})
		}
	}

	for _, r := range e.regencies {
		if matchRegency(r, query) {
			results = append(results, drivers.SearchResult{
				Type: "regency",
				ID:   r.ID,
				Code: r.Code,
				Name: r.Name,
				Path: e.regencyPath(r),
			})
		}
	}

	for _, d := range e.districts {
		if matchDistrict(d, query) {
			results = append(results, drivers.SearchResult{
				Type: "district",
				ID:   d.ID,
				Code: d.Code,
				Name: d.Name,
				Path: e.districtPath(d),
			})
		}
	}

	for _, v := range e.villages {
		if matchVillage(v, query) {
			results = append(results, drivers.SearchResult{
				Type: "village",
				ID:   v.ID,
				Code: v.Code,
				Name: v.Name,
				Path: e.villagePath(v),
			})
		}
	}

	if opts.Offset >= len(results) {
		return nil
	}
	results = results[opts.Offset:]
	if len(results) > limit {
		results = results[:limit]
	}

	return results
}

func matchProvince(p domain.Province, query string) bool {
	if strings.Contains(strings.ToLower(p.Name), query) || strings.Contains(strings.ToLower(p.Code), query) {
		return true
	}
	for _, alias := range p.Aliases {
		if strings.Contains(strings.ToLower(alias), query) {
			return true
		}
	}
	return false
}

func matchRegency(r domain.Regency, query string) bool {
	return strings.Contains(strings.ToLower(r.Name), query) || strings.Contains(strings.ToLower(r.Code), query)
}

func matchDistrict(d domain.District, query string) bool {
	return strings.Contains(strings.ToLower(d.Name), query) || strings.Contains(strings.ToLower(d.Code), query)
}

func matchVillage(v domain.Village, query string) bool {
	return strings.Contains(strings.ToLower(v.Name), query) || strings.Contains(strings.ToLower(v.Code), query)
}

func (e *InMemoryEngine) regencyPath(r domain.Regency) string {
	if p, ok := e.provinceByID[r.ProvinceID]; ok {
		return p.Name + " > " + r.Name
	}
	return r.Name
}

func (e *InMemoryEngine) districtPath(d domain.District) string {
	if r, ok := e.regencyByID[d.RegencyID]; ok {
		return e.regencyPath(r) + " > " + d.Name
	}
	return d.Name
}

func (e *InMemoryEngine) villagePath(v domain.Village) string {
	if d, ok := e.districtByID[v.DistrictID]; ok {
		return e.districtPath(d) + " > " + v.Name
	}
	return v.Name
}
