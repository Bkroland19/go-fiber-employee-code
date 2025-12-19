package services

import (
	"errors"

	"github.com/Bkroland19/go-fiber-employee-api/config"
	"github.com/Bkroland19/go-fiber-employee-api/models"
	"github.com/Bkroland19/go-fiber-employee-api/utils"
	"golang.org/x/crypto/bcrypt"
)

func Register(email, password string) (*models.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return nil, err
	}

	user := models.User{
		Email:    email,
		Password: string(hashedPassword),
	}

	if err := config.DB.Create(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func Login(email, password string) (string, error) {
	var user models.User

	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return "", errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}

	return utils.GenerateJWT(user.ID)
}
