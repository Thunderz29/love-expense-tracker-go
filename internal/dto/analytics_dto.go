package dto

type SpendingComparisonResponse struct {
	You     float64 `json:"you"`
	Partner float64 `json:"partner"`
	Winner  string  `json:"winner"`
}
