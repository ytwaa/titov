package models

type CategoryTotal struct {
	Category string  `json:"category"`
	Total    float64 `json:"total"`
}

type MonthTotal struct {
	Month int     `json:"month"`
	Total float64 `json:"total"`
}
