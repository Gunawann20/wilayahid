package domain

type Village struct {
	ID         string `json:"id"`
	DistrictID string `json:"district_id"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	IsActive   bool   `json:"is_active"`
}
