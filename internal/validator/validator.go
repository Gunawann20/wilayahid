package validator

import (
	"fmt"
	"strings"

	"wilayahid/internal/domain"
)

type Issue struct {
	Rule    string
	Message string
}

func (i Issue) Error() string {
	return fmt.Sprintf("[%s] %s", i.Rule, i.Message)
}

type Result struct {
	Issues []Issue
}

func (r Result) OK() bool {
	return len(r.Issues) == 0
}

func (r Result) Error() string {
	if r.OK() {
		return ""
	}
	msgs := make([]string, len(r.Issues))
	for i, issue := range r.Issues {
		msgs[i] = issue.Error()
	}
	return strings.Join(msgs, "\n")
}

type Source interface {
	Provinces() []domain.Province
	Regencies() []domain.Regency
	Districts() []domain.District
	Metadata() domain.Metadata
	AllVillages() ([]domain.Village, error)
}

func Validate(data Source) Result {
	var issues []Issue

	provinces := data.Provinces()
	regencies := data.Regencies()
	districts := data.Districts()
	villages, err := data.AllVillages()
	if err != nil {
		return Result{Issues: []Issue{{Rule: "load_villages", Message: err.Error()}}}
	}

	issues = append(issues, checkUniqueIDs("province", provincesIDs(provinces))...)
	issues = append(issues, checkUniqueCodes("province", provincesCodes(provinces))...)
	issues = append(issues, checkUniqueIDs("regency", regenciesIDs(regencies))...)
	issues = append(issues, checkUniqueCodes("regency", regenciesCodes(regencies))...)
	issues = append(issues, checkUniqueIDs("district", districtsIDs(districts))...)
	issues = append(issues, checkUniqueCodes("district", districtsCodes(districts))...)
	issues = append(issues, checkUniqueIDs("village", villagesIDs(villages))...)
	issues = append(issues, checkUniqueCodes("village", villagesCodes(villages))...)

	provinceByID := indexProvinces(provinces)
	regencyByID := indexRegencies(regencies)
	districtByID := indexDistricts(districts)

	for _, r := range regencies {
		if _, ok := provinceByID[r.ProvinceID]; !ok {
			issues = append(issues, Issue{
				Rule:    "parent_hierarchy",
				Message: fmt.Sprintf("regency %s references missing province %s", r.ID, r.ProvinceID),
			})
		}
	}

	for _, d := range districts {
		if _, ok := regencyByID[d.RegencyID]; !ok {
			issues = append(issues, Issue{
				Rule:    "parent_hierarchy",
				Message: fmt.Sprintf("district %s references missing regency %s", d.ID, d.RegencyID),
			})
		}
	}

	for _, v := range villages {
		if _, ok := districtByID[v.DistrictID]; !ok {
			issues = append(issues, Issue{
				Rule:    "parent_hierarchy",
				Message: fmt.Sprintf("village %s references missing district %s", v.ID, v.DistrictID),
			})
		}
	}

	for _, r := range regencies {
		if r.IsActive {
			p, ok := provinceByID[r.ProvinceID]
			if ok && !p.IsActive {
				issues = append(issues, Issue{
					Rule:    "active_parent",
					Message: fmt.Sprintf("active regency %s has inactive province %s", r.ID, r.ProvinceID),
				})
			}
		}
	}

	for _, d := range districts {
		if d.IsActive {
			r, ok := regencyByID[d.RegencyID]
			if ok && !r.IsActive {
				issues = append(issues, Issue{
					Rule:    "active_parent",
					Message: fmt.Sprintf("active district %s has inactive regency %s", d.ID, d.RegencyID),
				})
			}
		}
	}

	for _, v := range villages {
		if v.IsActive {
			d, ok := districtByID[v.DistrictID]
			if ok && !d.IsActive {
				issues = append(issues, Issue{
					Rule:    "active_parent",
					Message: fmt.Sprintf("active village %s has inactive district %s", v.ID, v.DistrictID),
				})
			}
		}
	}

	meta := data.Metadata()
	if meta.TotalProvinces != len(provinces) {
		issues = append(issues, Issue{
			Rule:    "metadata_count",
			Message: fmt.Sprintf("total_provinces=%d but found %d records", meta.TotalProvinces, len(provinces)),
		})
	}
	if meta.TotalRegencies != len(regencies) {
		issues = append(issues, Issue{
			Rule:    "metadata_count",
			Message: fmt.Sprintf("total_regencies=%d but found %d records", meta.TotalRegencies, len(regencies)),
		})
	}
	if meta.TotalDistricts != len(districts) {
		issues = append(issues, Issue{
			Rule:    "metadata_count",
			Message: fmt.Sprintf("total_districts=%d but found %d records", meta.TotalDistricts, len(districts)),
		})
	}
	if meta.TotalVillages != len(villages) {
		issues = append(issues, Issue{
			Rule:    "metadata_count",
			Message: fmt.Sprintf("total_villages=%d but found %d records", meta.TotalVillages, len(villages)),
		})
	}

	return Result{Issues: issues}
}

func checkUniqueIDs(entity string, ids []string) []Issue {
	seen := make(map[string]struct{})
	var issues []Issue
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			issues = append(issues, Issue{
				Rule:    "unique_id",
				Message: fmt.Sprintf("%s duplicate id: %s", entity, id),
			})
			continue
		}
		seen[id] = struct{}{}
	}
	return issues
}

func checkUniqueCodes(entity string, codes []string) []Issue {
	seen := make(map[string]struct{})
	var issues []Issue
	for _, code := range codes {
		if _, ok := seen[code]; ok {
			issues = append(issues, Issue{
				Rule:    "unique_code",
				Message: fmt.Sprintf("%s duplicate code: %s", entity, code),
			})
			continue
		}
		seen[code] = struct{}{}
	}
	return issues
}

func indexProvinces(items []domain.Province) map[string]domain.Province {
	m := make(map[string]domain.Province, len(items))
	for _, item := range items {
		m[item.ID] = item
	}
	return m
}

func indexRegencies(items []domain.Regency) map[string]domain.Regency {
	m := make(map[string]domain.Regency, len(items))
	for _, item := range items {
		m[item.ID] = item
	}
	return m
}

func indexDistricts(items []domain.District) map[string]domain.District {
	m := make(map[string]domain.District, len(items))
	for _, item := range items {
		m[item.ID] = item
	}
	return m
}

func provincesIDs(items []domain.Province) []string {
	ids := make([]string, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}
	return ids
}

func provincesCodes(items []domain.Province) []string {
	codes := make([]string, len(items))
	for i, item := range items {
		codes[i] = item.Code
	}
	return codes
}

func regenciesIDs(items []domain.Regency) []string {
	ids := make([]string, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}
	return ids
}

func regenciesCodes(items []domain.Regency) []string {
	codes := make([]string, len(items))
	for i, item := range items {
		codes[i] = item.Code
	}
	return codes
}

func districtsIDs(items []domain.District) []string {
	ids := make([]string, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}
	return ids
}

func districtsCodes(items []domain.District) []string {
	codes := make([]string, len(items))
	for i, item := range items {
		codes[i] = item.Code
	}
	return codes
}

func villagesIDs(items []domain.Village) []string {
	ids := make([]string, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}
	return ids
}

func villagesCodes(items []domain.Village) []string {
	codes := make([]string, len(items))
	for i, item := range items {
		codes[i] = item.Code
	}
	return codes
}
