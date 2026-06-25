package validator_test

import (
	"testing"

	"wilayahid/internal/dataset"
	"wilayahid/internal/domain"
	"wilayahid/internal/validator"
)

func TestValidateValidFixture(t *testing.T) {
	data, err := dataset.Load("testdata")
	if err != nil {
		t.Fatalf("load fixture: %v", err)
	}

	result := validator.Validate(data)
	if !result.OK() {
		t.Fatalf("expected valid dataset, got: %s", result.Error())
	}
}

func TestValidateDuplicateProvinceCode(t *testing.T) {
	issues := validator.Validate(&fakeDataset{
		provinces: []domain.Province{
			{ID: "1", Code: "32", Name: "A", IsActive: true},
			{ID: "2", Code: "32", Name: "B", IsActive: true},
		},
		regencies: []domain.Regency{},
		districts: []domain.District{},
		villages:  []domain.Village{},
		metadata: domain.Metadata{
			TotalProvinces: 2,
		},
	})

	if issues.OK() {
		t.Fatal("expected duplicate code validation failure")
	}
}

func TestValidateInactiveParent(t *testing.T) {
	issues := validator.Validate(&fakeDataset{
		provinces: []domain.Province{
			{ID: "32", Code: "32", Name: "Jawa Barat", IsActive: false},
		},
		regencies: []domain.Regency{
			{ID: "3201", ProvinceID: "32", Code: "3201", Name: "Bogor", IsActive: true},
		},
		districts: []domain.District{},
		villages:  []domain.Village{},
		metadata: domain.Metadata{
			TotalProvinces: 1,
			TotalRegencies: 1,
		},
	})

	if issues.OK() {
		t.Fatal("expected active parent validation failure")
	}
}

type fakeDataset struct {
	provinces []domain.Province
	regencies []domain.Regency
	districts []domain.District
	villages  []domain.Village
	metadata  domain.Metadata
}

func (f *fakeDataset) Provinces() []domain.Province       { return f.provinces }
func (f *fakeDataset) Regencies() []domain.Regency         { return f.regencies }
func (f *fakeDataset) Districts() []domain.District       { return f.districts }
func (f *fakeDataset) Metadata() domain.Metadata          { return f.metadata }
func (f *fakeDataset) AllVillages() ([]domain.Village, error) { return f.villages, nil }
