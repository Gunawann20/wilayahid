package domain

type Province struct {
	ID             string   `json:"id"`
	Code           string   `json:"code"`
	Name           string   `json:"name"`
	Aliases        []string `json:"aliases,omitempty"`
	IsActive       bool     `json:"is_active"`
	EffectiveFrom  string   `json:"effective_from"`
	EffectiveUntil *string  `json:"effective_until"`
}
