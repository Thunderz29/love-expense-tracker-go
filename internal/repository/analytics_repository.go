package repository

import (
	"love-expense-tracker-go/config"
	"love-expense-tracker-go/internal/dto"
	"love-expense-tracker-go/internal/model"
)

func GetSpendingComparison(
	userID uint,
) (dto.SpendingComparisonResponse, error) {

	var result dto.SpendingComparisonResponse

	config.DB.
		Model(&model.Expense{}).
		Select("COALESCE(SUM(amount),0)").
		Where("user_id = ?", userID).
		Scan(&result.You)

	config.DB.
		Model(&model.Expense{}).
		Select("COALESCE(SUM(amount),0)").
		Where("user_id = ? AND split_bill = ?", userID, true).
		Scan(&result.Partner)

	if result.You > result.Partner {
		result.Winner = "you"
	} else {
		result.Winner = "partner"
	}

	return result, nil
}
