package wilayah

import "wilayahid/internal/drivers"

type SearchOptions = drivers.SearchOptions
type SearchResult = drivers.SearchResult

type TreeNode struct {
	ID       string     `json:"id"`
	Type     string     `json:"type"`
	Code     string     `json:"code"`
	Name     string     `json:"name"`
	Children []TreeNode `json:"children,omitempty"`
}

type AncestorItem struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type AncestorChain struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	Code      string         `json:"code"`
	Name      string         `json:"name"`
	Ancestors []AncestorItem `json:"ancestors"`
}
