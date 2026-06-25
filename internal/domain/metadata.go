package domain

type Metadata struct {
	Version         string `json:"version"`
	Source          string `json:"source"`
	ReleaseDate     string `json:"release_date"`
	TotalProvinces  int    `json:"total_provinces"`
	TotalRegencies  int    `json:"total_regencies"`
	TotalDistricts  int    `json:"total_districts"`
	TotalVillages   int    `json:"total_villages"`
}
