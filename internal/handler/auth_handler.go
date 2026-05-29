package handler

import (
	"love-expense-tracker-go/internal/dto"
	"love-expense-tracker-go/internal/service"
	"love-expense-tracker-go/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Register(c *gin.Context) {

	var req dto.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})

		return
	}

	err := service.Register(req)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})

		return
	}

	utils.SuccessResponse(
		c,
		http.StatusCreated,
		"register success",
		nil,
	)
}

func Login(c *gin.Context) {

	var req dto.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			utils.FormatValidationError(err),
		)

		return
	}

	token, err := service.Login(req)

	if err != nil {

		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			utils.FormatValidationError(err),
		)

		return
	}

	utils.SuccessResponse(
		c,
		http.StatusOK,
		"login success",
		gin.H{
			"token": token,
		},
	)
}
