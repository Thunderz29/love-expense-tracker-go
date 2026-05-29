package service

import (
	"errors"
	"love-expense-tracker-go/internal/dto"
	"love-expense-tracker-go/internal/model"
	"love-expense-tracker-go/internal/repository"
	"time"
)

func CreateExpense(userID uint, req dto.ExpenseRequest) error {

	expenseDate, err := time.Parse("2006-01-02", req.ExpenseDate)

	if err != nil {
		return errors.New("invalid expense date format")
	}

	expense := model.Expense{
		UserID:      userID,
		Title:       req.Title,
		Category:    req.Category,
		Amount:      req.Amount,
		ExpenseDate: expenseDate,
		Note:        req.Note,
		SplitBill:   req.SplitBill,
		PartnerName: req.PartnerName,
	}

	return repository.CreateExpense(&expense)
}

func GetSummary(userID uint) (dto.SummaryResponse, error) {
	return repository.GetExpenseSummary(userID)
}

func GetExpenses(
	userID uint,
	category string,
	month string,
	page int,
	limit int,
	sort string,
) ([]model.Expense, error) {

	return repository.GetExpensesByUser(
		userID,
		category,
		month,
		page,
		limit,
		sort,
	)
}

func UpdateExpense(
	userID uint,
	id uint,
	req dto.ExpenseRequest,
) error {

	expense, err := repository.GetExpenseByID(id)

	if err != nil {
		return errors.New("expense not found")
	}

	if expense.UserID != userID {
		return errors.New("unauthorized")
	}

	expenseDate, err := time.Parse("2006-01-02", req.ExpenseDate)

	if err != nil {
		return errors.New("invalid expense date")
	}

	expense.Title = req.Title
	expense.Category = req.Category
	expense.Amount = req.Amount
	expense.ExpenseDate = expenseDate
	expense.Note = req.Note
	expense.SplitBill = req.SplitBill
	expense.PartnerName = req.PartnerName

	return repository.UpdateExpense(&expense)
}

func DeleteExpense(userID uint, id uint) error {

	expense, err := repository.GetExpenseByID(id)

	if err != nil {
		return errors.New("expense not found")
	}

	if expense.UserID != userID {
		return errors.New("unauthorized")
	}

	return repository.DeleteExpense(&expense)
}
