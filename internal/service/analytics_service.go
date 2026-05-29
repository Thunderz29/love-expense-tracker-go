package service

import (
	"love-expense-tracker-go/internal/dto"
	"love-expense-tracker-go/internal/repository"
)

func GetSpendingComparison(
	userID uint,
) (dto.SpendingComparisonResponse, error) {

	return repository.GetSpendingComparison(userID)
}
