package release

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"

	"wilayahid/internal/dataset"
	"wilayahid/internal/domain"
)

type EntityChanges struct {
	Added   []any `json:"added"`
	Updated []any `json:"updated"`
	Removed []any `json:"removed"`
}

type ReleaseDocument struct {
	Version string                   `json:"version"`
	Changes map[string]EntityChanges `json:"changes"`
}

type MigrationDocument struct {
	From    string                   `json:"from"`
	To      string                   `json:"to"`
	Changes map[string]EntityChanges `json:"changes"`
}

type Builder struct {
	outputPath string
}

func NewBuilder(outputPath string) *Builder {
	return &Builder{outputPath: outputPath}
}

func (b *Builder) Build(fromPath, toPath, fromVersion, toVersion string, updateMetadata bool) error {
	fromData, err := dataset.Load(fromPath)
	if err != nil {
		return fmt.Errorf("load from dataset: %w", err)
	}

	toData, err := dataset.Load(toPath)
	if err != nil {
		return fmt.Errorf("load to dataset: %w", err)
	}

	fromVillages, err := fromData.AllVillages()
	if err != nil {
		return fmt.Errorf("load from villages: %w", err)
	}

	toVillages, err := toData.AllVillages()
	if err != nil {
		return fmt.Errorf("load to villages: %w", err)
	}

	changes := map[string]EntityChanges{
		"provinces": diffEntities(fromData.Provinces(), toData.Provinces()),
		"regencies": diffEntities(fromData.Regencies(), toData.Regencies()),
		"districts": diffEntities(fromData.Districts(), toData.Districts()),
		"villages":  diffEntities(fromVillages, toVillages),
	}

	releaseDoc := ReleaseDocument{
		Version: toVersion,
		Changes: changes,
	}

	migrationDoc := MigrationDocument{
		From:    fromVersion,
		To:      toVersion,
		Changes: changes,
	}

	if err := b.writeJSON(filepath.Join(b.outputPath, "releases", toVersion+".json"), releaseDoc); err != nil {
		return err
	}

	migrationName := fmt.Sprintf("%s_to_%s.json", fromVersion, toVersion)
	if err := b.writeJSON(filepath.Join(b.outputPath, "migrations", migrationName), migrationDoc); err != nil {
		return err
	}

	if updateMetadata {
		meta := toData.Metadata()
		meta.Version = toVersion
		meta.TotalProvinces = len(toData.Provinces())
		meta.TotalRegencies = len(toData.Regencies())
		meta.TotalDistricts = len(toData.Districts())
		meta.TotalVillages = len(toVillages)

		if err := b.writeJSON(filepath.Join(toPath, "metadata.json"), meta); err != nil {
			return err
		}
	}

	return nil
}

func diffEntities[T any](from, to []T) EntityChanges {
	fromMap := make(map[string]T)
	toMap := make(map[string]T)

	for _, item := range from {
		id := entityID(item)
		fromMap[id] = item
	}
	for _, item := range to {
		id := entityID(item)
		toMap[id] = item
	}

	var changes EntityChanges

	for id, item := range toMap {
		if _, ok := fromMap[id]; !ok {
			changes.Added = append(changes.Added, item)
		} else if !reflect.DeepEqual(fromMap[id], item) {
			changes.Updated = append(changes.Updated, item)
		}
	}

	for id, item := range fromMap {
		if _, ok := toMap[id]; !ok {
			changes.Removed = append(changes.Removed, item)
		}
	}

	if changes.Added == nil {
		changes.Added = []any{}
	}
	if changes.Updated == nil {
		changes.Updated = []any{}
	}
	if changes.Removed == nil {
		changes.Removed = []any{}
	}

	return changes
}

func entityID(item any) string {
	switch v := item.(type) {
	case domain.Province:
		return v.ID
	case domain.Regency:
		return v.ID
	case domain.District:
		return v.ID
	case domain.Village:
		return v.ID
	default:
		return ""
	}
}

func (b *Builder) writeJSON(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create dir for %s: %w", path, err)
	}

	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal %s: %w", path, err)
	}
	data = append(data, '\n')

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	return nil
}
