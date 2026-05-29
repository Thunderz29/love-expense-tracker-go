package handler

import (
	"love-expense-tracker-go/internal/dto"
	"love-expense-tracker-go/internal/service"
	"love-expense-tracker-go/internal/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func CreateExpense(c *gin.Context) {

	var req dto.ExpenseRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})

		return
	}

	userID := c.MustGet("user_id").(uint)

	err := service.CreateExpense(userID, req)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})

		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "expense created",
	})
}

func GetExpenses(c *gin.Context) {

	userID := c.MustGet("user_id").(uint)

	category := c.Query("category")
	month := c.Query("month")
	sort := c.DefaultQuery("sort", "created_at DESC")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	expenses, err := service.GetExpenses(
		userID,
		category,
		month,
		page,
		limit,
		sort,
	)

	if err != nil {

		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			err.Error(),
		)

		return
	}

	utils.SuccessResponse(
		c,
		http.StatusOK,
		"expenses fetched",
		expenses,
	)
}

func GetSummary(c *gin.Context) {

	userID := c.MustGet("user_id").(uint)

	summary, err := service.GetSummary(userID)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": summary,
	})
}

func UpdateExpense(c *gin.Context) {

	var req dto.ExpenseRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})

		return
	}

	idParam := c.Param("id")

	id, _ := strconv.Atoi(idParam)

	userID := c.MustGet("user_id").(uint)

	err := service.UpdateExpense(
		userID,
		uint(id),
		req,
	)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "expense updated",
	})
}

func DeleteExpense(c *gin.Context) {

	idParam := c.Param("id")

	id, _ := strconv.Atoi(idParam)

	userID := c.MustGet("user_id").(uint)

	err := service.DeleteExpense(
		userID,
		uint(id),
	)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "expense deleted",
	})
}
