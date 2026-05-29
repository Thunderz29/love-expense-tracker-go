package dto

type ExpenseRequest struct {
	Title       string  `json:"title" binding:"required"`
	Category    string  `json:"category" binding:"required"`
	Amount      float64 `json:"amount" binding:"required"`
	ExpenseDate string  `json:"expense_date" binding:"required"`
	Note        string  `json:"note"`
	SplitBill   bool    `json:"split_bill"`
	PartnerName string  `json:"partner_name"`
}
