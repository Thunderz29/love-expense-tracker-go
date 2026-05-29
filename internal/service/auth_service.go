package service

import (
	"errors"
	"love-expense-tracker-go/internal/dto"
	"love-expense-tracker-go/internal/model"
	"love-expense-tracker-go/internal/repository"
	"love-expense-tracker-go/internal/utils"

	"golang.org/x/crypto/bcrypt"
)

func Register(req dto.RegisterRequest) error {

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return err
	}

	user := model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	return repository.CreateUser(&user)
}

func Login(req dto.LoginRequest) (string, error) {

	user, err := repository.GetUserByEmail(req.Email)

	if err != nil {
		return "", errors.New("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(req.Password),
	)

	if err != nil {
		return "", errors.New("invalid email or password")
	}

	token, err := utils.GenerateToken(user.ID)

	if err != nil {
		return "", err
	}

	return token, nil
}
