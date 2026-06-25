package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"wilayahid/internal/domain"
)

type StringSlice []string

func (s StringSlice) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	data, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return string(data), nil
}

func (s *StringSlice) Scan(value any) error {
	if value == nil {
		*s = StringSlice{}
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, s)
	case string:
		return json.Unmarshal([]byte(v), s)
	default:
		return fmt.Errorf("unsupported type for StringSlice: %T", value)
	}
}

type Province struct {
	ID             string      `gorm:"primaryKey;size:16"`
	Code           string      `gorm:"size:16;not null;index"`
	Name           string      `gorm:"size:255;not null;index"`
	Aliases        StringSlice `gorm:"type:jsonb"`
	IsActive       bool        `gorm:"not null;index"`
	EffectiveFrom  string      `gorm:"size:10"`
	EffectiveUntil *string     `gorm:"size:10"`
}

func (Province) TableName() string { return "provinces" }

type Regency struct {
	ID         string `gorm:"primaryKey;size:16"`
	ProvinceID string `gorm:"size:16;not null;index"`
	Code       string `gorm:"size:16;not null;index"`
	Name       string `gorm:"size:255;not null;index"`
	IsActive   bool   `gorm:"not null;index"`
}

func (Regency) TableName() string { return "regencies" }

type District struct {
	ID        string `gorm:"primaryKey;size:16"`
	RegencyID string `gorm:"size:16;not null;index"`
	Code      string `gorm:"size:16;not null;index"`
	Name      string `gorm:"size:255;not null;index"`
	IsActive  bool   `gorm:"not null;index"`
}

func (District) TableName() string { return "districts" }

type Village struct {
	ID         string `gorm:"primaryKey;size:16"`
	DistrictID string `gorm:"size:16;not null;index"`
	Code       string `gorm:"size:16;not null;index"`
	Name       string `gorm:"size:255;not null;index"`
	IsActive   bool   `gorm:"not null;index"`
}

func (Village) TableName() string { return "villages" }

func ProvinceFromDomain(p domain.Province) Province {
	return Province{
		ID:             p.ID,
		Code:           p.Code,
		Name:           p.Name,
		Aliases:        StringSlice(p.Aliases),
		IsActive:       p.IsActive,
		EffectiveFrom:  p.EffectiveFrom,
		EffectiveUntil: p.EffectiveUntil,
	}
}

func RegencyFromDomain(r domain.Regency) Regency {
	return Regency{
		ID:         r.ID,
		ProvinceID: r.ProvinceID,
		Code:       r.Code,
		Name:       r.Name,
		IsActive:   r.IsActive,
	}
}

func DistrictFromDomain(d domain.District) District {
	return District{
		ID:        d.ID,
		RegencyID: d.RegencyID,
		Code:      d.Code,
		Name:      d.Name,
		IsActive:  d.IsActive,
	}
}

func VillageFromDomain(v domain.Village) Village {
	return Village{
		ID:         v.ID,
		DistrictID: v.DistrictID,
		Code:       v.Code,
		Name:       v.Name,
		IsActive:   v.IsActive,
	}
}

func (p Province) ToDomain() domain.Province {
	return domain.Province{
		ID:             p.ID,
		Code:           p.Code,
		Name:           p.Name,
		Aliases:        []string(p.Aliases),
		IsActive:       p.IsActive,
		EffectiveFrom:  p.EffectiveFrom,
		EffectiveUntil: p.EffectiveUntil,
	}
}

func (r Regency) ToDomain() domain.Regency {
	return domain.Regency{
		ID:         r.ID,
		ProvinceID: r.ProvinceID,
		Code:       r.Code,
		Name:       r.Name,
		IsActive:   r.IsActive,
	}
}

func (d District) ToDomain() domain.District {
	return domain.District{
		ID:        d.ID,
		RegencyID: d.RegencyID,
		Code:      d.Code,
		Name:      d.Name,
		IsActive:  d.IsActive,
	}
}

func (v Village) ToDomain() domain.Village {
	return domain.Village{
		ID:         v.ID,
		DistrictID: v.DistrictID,
		Code:       v.Code,
		Name:       v.Name,
		IsActive:   v.IsActive,
	}
}
