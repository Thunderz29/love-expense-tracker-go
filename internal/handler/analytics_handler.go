package handler

import (
	"love-expense-tracker-go/internal/service"
	"love-expense-tracker-go/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetAnalytics(c *gin.Context) {

	userID := c.MustGet("user_id").(uint)

	result, err := service.GetSpendingComparison(userID)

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
		"analytics fetched",
		result,
	)
}
