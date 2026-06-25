package dataset

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"wilayahid/internal/domain"
)

type Dataset struct {
	path string

	provinces []domain.Province
	regencies []domain.Regency
	districts []domain.District
	metadata  domain.Metadata

	villageCache map[string][]domain.Village
	villageMu    sync.RWMutex
}

func Load(path string) (*Dataset, error) {
	d := &Dataset{
		path:         path,
		villageCache: make(map[string][]domain.Village),
	}

	if err := d.loadCore(); err != nil {
		return nil, err
	}

	return d, nil
}

func (d *Dataset) Path() string {
	return d.path
}

func (d *Dataset) Provinces() []domain.Province {
	return d.provinces
}

func (d *Dataset) Regencies() []domain.Regency {
	return d.regencies
}

func (d *Dataset) Districts() []domain.District {
	return d.districts
}

func (d *Dataset) Metadata() domain.Metadata {
	return d.metadata
}

func (d *Dataset) VillagesForProvince(provinceCode string) ([]domain.Village, error) {
	d.villageMu.RLock()
	if villages, ok := d.villageCache[provinceCode]; ok {
		d.villageMu.RUnlock()
		return villages, nil
	}
	d.villageMu.RUnlock()

	d.villageMu.Lock()
	defer d.villageMu.Unlock()

	if villages, ok := d.villageCache[provinceCode]; ok {
		return villages, nil
	}

	path := filepath.Join(d.path, "villages", provinceCode+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			d.villageCache[provinceCode] = []domain.Village{}
			return d.villageCache[provinceCode], nil
		}
		return nil, fmt.Errorf("read villages %s: %w", path, err)
	}

	var villages []domain.Village
	if err := json.Unmarshal(data, &villages); err != nil {
		return nil, fmt.Errorf("parse villages %s: %w", path, err)
	}

	d.villageCache[provinceCode] = villages
	return villages, nil
}

func (d *Dataset) AllVillages() ([]domain.Village, error) {
	provinceCodes := make(map[string]struct{})
	for _, p := range d.provinces {
		provinceCodes[p.Code] = struct{}{}
	}

	var all []domain.Village
	for code := range provinceCodes {
		villages, err := d.VillagesForProvince(code)
		if err != nil {
			return nil, err
		}
		all = append(all, villages...)
	}

	villageDir := filepath.Join(d.path, "villages")
	entries, err := os.ReadDir(villageDir)
	if err != nil {
		if os.IsNotExist(err) {
			return all, nil
		}
		return nil, fmt.Errorf("read villages dir: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		code := entry.Name()[:len(entry.Name())-5]
		if _, ok := provinceCodes[code]; ok {
			continue
		}
		villages, err := d.VillagesForProvince(code)
		if err != nil {
			return nil, err
		}
		all = append(all, villages...)
	}

	return all, nil
}

func (d *Dataset) loadCore() error {
	if err := d.readJSON("provinces.json", &d.provinces); err != nil {
		return err
	}
	if err := d.readJSON("regencies.json", &d.regencies); err != nil {
		return err
	}
	if err := d.readJSON("districts.json", &d.districts); err != nil {
		return err
	}
	if err := d.readJSON("metadata.json", &d.metadata); err != nil {
		return err
	}
	return nil
}

func (d *Dataset) readJSON(filename string, dest any) error {
	path := filepath.Join(d.path, filename)
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}
