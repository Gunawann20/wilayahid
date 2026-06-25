package domain

type Regency struct {
	ID         string `json:"id"`
	ProvinceID string `json:"province_id"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	IsActive   bool   `json:"is_active"`
}
