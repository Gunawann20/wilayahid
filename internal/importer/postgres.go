package importer

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"wilayahid/internal/dataset"
	"wilayahid/internal/drivers/database/models"
	"wilayahid/internal/validator"
)

type PostgresImporter struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewPostgresImporter(db *gorm.DB, logger *zap.Logger) *PostgresImporter {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &PostgresImporter{db: db, logger: logger}
}

func (i *PostgresImporter) Import(ctx context.Context, path string, skipValidation bool) error {
	data, err := dataset.Load(path)
	if err != nil {
		return err
	}

	if !skipValidation {
		result := validator.Validate(data)
		if !result.OK() {
			return fmt.Errorf("validation failed:\n%s", result.Error())
		}
	}

	villages, err := data.AllVillages()
	if err != nil {
		return err
	}

	return i.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("TRUNCATE TABLE villages, districts, regencies, provinces RESTART IDENTITY CASCADE").Error; err != nil {
			return fmt.Errorf("truncate tables: %w", err)
		}

		provinceRows := make([]models.Province, len(data.Provinces()))
		for idx, p := range data.Provinces() {
			provinceRows[idx] = models.ProvinceFromDomain(p)
		}
		if len(provinceRows) > 0 {
			if err := tx.CreateInBatches(provinceRows, 500).Error; err != nil {
				return fmt.Errorf("insert provinces: %w", err)
			}
		}
		i.logger.Info("imported provinces", zap.Int("count", len(provinceRows)))

		regencyRows := make([]models.Regency, len(data.Regencies()))
		for idx, r := range data.Regencies() {
			regencyRows[idx] = models.RegencyFromDomain(r)
		}
		if len(regencyRows) > 0 {
			if err := tx.CreateInBatches(regencyRows, 500).Error; err != nil {
				return fmt.Errorf("insert regencies: %w", err)
			}
		}
		i.logger.Info("imported regencies", zap.Int("count", len(regencyRows)))

		districtRows := make([]models.District, len(data.Districts()))
		for idx, d := range data.Districts() {
			districtRows[idx] = models.DistrictFromDomain(d)
		}
		if len(districtRows) > 0 {
			if err := tx.CreateInBatches(districtRows, 500).Error; err != nil {
				return fmt.Errorf("insert districts: %w", err)
			}
		}
		i.logger.Info("imported districts", zap.Int("count", len(districtRows)))

		villageRows := make([]models.Village, len(villages))
		for idx, v := range villages {
			villageRows[idx] = models.VillageFromDomain(v)
		}
		if len(villageRows) > 0 {
			if err := tx.CreateInBatches(villageRows, 500).Error; err != nil {
				return fmt.Errorf("insert villages: %w", err)
			}
		}
		i.logger.Info("imported villages", zap.Int("count", len(villageRows)))

		return nil
	})
}
