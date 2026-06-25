package database

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"wilayahid/internal/domain"
	"wilayahid/internal/drivers"
	"wilayahid/internal/drivers/database/models"
	"wilayahid/internal/search"
)

type Driver struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Driver {
	return &Driver{db: db}
}

func (d *Driver) Provinces(ctx context.Context) ([]domain.Province, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var rows []models.Province
	if err := d.db.WithContext(ctx).Order("code asc").Find(&rows).Error; err != nil {
		return nil, err
	}

	result := make([]domain.Province, len(rows))
	for i, row := range rows {
		result[i] = row.ToDomain()
	}
	return result, nil
}

func (d *Driver) Regencies(ctx context.Context, provinceID string) ([]domain.Regency, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var rows []models.Regency
	if err := d.db.WithContext(ctx).Where("province_id = ?", provinceID).Order("code asc").Find(&rows).Error; err != nil {
		return nil, err
	}

	result := make([]domain.Regency, len(rows))
	for i, row := range rows {
		result[i] = row.ToDomain()
	}
	return result, nil
}

func (d *Driver) Districts(ctx context.Context, regencyID string) ([]domain.District, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var rows []models.District
	if err := d.db.WithContext(ctx).Where("regency_id = ?", regencyID).Order("code asc").Find(&rows).Error; err != nil {
		return nil, err
	}

	result := make([]domain.District, len(rows))
	for i, row := range rows {
		result[i] = row.ToDomain()
	}
	return result, nil
}

func (d *Driver) Villages(ctx context.Context, districtID string) ([]domain.Village, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var rows []models.Village
	if err := d.db.WithContext(ctx).Where("district_id = ?", districtID).Order("code asc").Find(&rows).Error; err != nil {
		return nil, err
	}

	result := make([]domain.Village, len(rows))
	for i, row := range rows {
		result[i] = row.ToDomain()
	}
	return result, nil
}

func (d *Driver) Version(ctx context.Context) (domain.Metadata, error) {
	if err := ctx.Err(); err != nil {
		return domain.Metadata{}, err
	}

	var counts struct {
		Provinces int64
		Regencies int64
		Districts int64
		Villages  int64
	}

	if err := d.db.WithContext(ctx).Model(&models.Province{}).Count(&counts.Provinces).Error; err != nil {
		return domain.Metadata{}, err
	}
	if err := d.db.WithContext(ctx).Model(&models.Regency{}).Count(&counts.Regencies).Error; err != nil {
		return domain.Metadata{}, err
	}
	if err := d.db.WithContext(ctx).Model(&models.District{}).Count(&counts.Districts).Error; err != nil {
		return domain.Metadata{}, err
	}
	if err := d.db.WithContext(ctx).Model(&models.Village{}).Count(&counts.Villages).Error; err != nil {
		return domain.Metadata{}, err
	}

	return domain.Metadata{
		Version:         "database",
		Source:          "postgresql",
		ReleaseDate:     "",
		TotalProvinces:  int(counts.Provinces),
		TotalRegencies:  int(counts.Regencies),
		TotalDistricts:  int(counts.Districts),
		TotalVillages:   int(counts.Villages),
	}, nil
}

func (d *Driver) Search(ctx context.Context, query string, opts drivers.SearchOptions) ([]drivers.SearchResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}

	provinces, err := d.Provinces(ctx)
	if err != nil {
		return nil, err
	}
	regencies, err := d.allRegencies(ctx)
	if err != nil {
		return nil, err
	}
	districts, err := d.allDistricts(ctx)
	if err != nil {
		return nil, err
	}
	villages, err := d.allVillages(ctx)
	if err != nil {
		return nil, err
	}

	engine := search.NewInMemoryEngine(provinces, regencies, districts, villages)
	return engine.Search(query, opts), nil
}

func (d *Driver) allRegencies(ctx context.Context) ([]domain.Regency, error) {
	var rows []models.Regency
	if err := d.db.WithContext(ctx).Find(&rows).Error; err != nil {
		return nil, err
	}
	result := make([]domain.Regency, len(rows))
	for i, row := range rows {
		result[i] = row.ToDomain()
	}
	return result, nil
}

func (d *Driver) allDistricts(ctx context.Context) ([]domain.District, error) {
	var rows []models.District
	if err := d.db.WithContext(ctx).Find(&rows).Error; err != nil {
		return nil, err
	}
	result := make([]domain.District, len(rows))
	for i, row := range rows {
		result[i] = row.ToDomain()
	}
	return result, nil
}

func (d *Driver) allVillages(ctx context.Context) ([]domain.Village, error) {
	var rows []models.Village
	if err := d.db.WithContext(ctx).Find(&rows).Error; err != nil {
		return nil, err
	}
	result := make([]domain.Village, len(rows))
	for i, row := range rows {
		result[i] = row.ToDomain()
	}
	return result, nil
}

func Open(dsn string) (*Driver, error) {
	db, err := openDB(dsn)
	if err != nil {
		return nil, err
	}
	return New(db), nil
}

func openDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgresOpen(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	return db, nil
}
