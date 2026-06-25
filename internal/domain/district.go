package domain

type District struct {
	ID        string `json:"id"`
	RegencyID string `json:"regency_id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	IsActive  bool   `json:"is_active"`
}
