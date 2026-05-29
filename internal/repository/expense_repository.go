package repository

import (
	"love-expense-tracker-go/config"
	"love-expense-tracker-go/internal/dto"
	"love-expense-tracker-go/internal/model"
)

func CreateExpense(expense *model.Expense) error {
	return config.DB.Create(expense).Error
}

func GetExpensesByUser(
	userID uint,
	category string,
	month string,
	page int,
	limit int,
	sort string,
) ([]model.Expense, error) {

	var expenses []model.Expense

	offset := (page - 1) * limit

	query := config.DB.Where("user_id = ?", userID)

	if category != "" {
		query = query.Where("category = ?", category)
	}

	if month != "" {
		query = query.Where("MONTH(expense_date) = ?", month)
	}

	if sort == "" {
		sort = "created_at DESC"
	}

	err := query.
		Order(sort).
		Limit(limit).
		Offset(offset).
		Find(&expenses).Error

	return expenses, err
}

func GetExpenseByID(id uint) (model.Expense, error) {

	var expense model.Expense

	err := config.DB.First(&expense, id).Error

	return expense, err
}

func UpdateExpense(expense *model.Expense) error {
	return config.DB.Save(expense).Error
}

func DeleteExpense(expense *model.Expense) error {
	return config.DB.Delete(expense).Error
}

func GetExpenseSummary(userID uint) (dto.SummaryResponse, error) {

	var summary dto.SummaryResponse

	config.DB.
		Model(&model.Expense{}).
		Select("COALESCE(SUM(amount),0)").
		Where("user_id = ?", userID).
		Scan(&summary.TotalExpense)

	config.DB.
		Model(&model.Expense{}).
		Select("COALESCE(SUM(amount),0)").
		Where("user_id = ? AND category = ?", userID, "Food").
		Scan(&summary.TotalFood)

	config.DB.
		Model(&model.Expense{}).
		Select("COALESCE(SUM(amount),0)").
		Where("user_id = ? AND category = ?", userID, "Transport").
		Scan(&summary.TotalTransport)

	config.DB.
		Model(&model.Expense{}).
		Select("COALESCE(SUM(amount),0)").
		Where("user_id = ? AND category = ?", userID, "Movie").
		Scan(&summary.TotalMovie)

	return summary, nil
}
