package dto

type SummaryResponse struct {
	TotalExpense   float64 `json:"total_expense"`
	TotalFood      float64 `json:"total_food"`
	TotalTransport float64 `json:"total_transport"`
	TotalMovie     float64 `json:"total_movie"`
}
