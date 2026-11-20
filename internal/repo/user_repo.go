package repo

import (
	"context"
	"errors"
	"fmt"
	"gorm-trial/internal/models"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserRepo struct {
	Database *gorm.DB
}

func GetUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{
		Database: db,
	}
}

var (
	ErrEmailAlreadyExists    = errors.New("email already registered")
	ErrUsernameAlreadyExists = errors.New("username already registered")
)

func (uR *UserRepo) InsertUser(ctx context.Context, email string, username string, password string) (*models.User, error) {
	ctx, cl := context.WithTimeout(ctx, time.Second*5)
	defer cl()

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to secure password: %w", err)
	}

	var user models.User = models.User{
		Email:    email,
		Password: string(hash),
		Username: username,
	}

	result := gorm.WithResult()
	err = gorm.G[models.User](uR.Database, result).Create(ctx, &user)

	// 1. Guard check: Check if an error actually occurred
	if err != nil {
		// 2. Check if GORM translated it to a duplicate key error
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			errStr := strings.ToLower(err.Error())

			// 3. Parse the message for the exact field names
			if strings.Contains(errStr, "email") {
				return nil, ErrEmailAlreadyExists
			}
			if strings.Contains(errStr, "username") {
				return nil, ErrUsernameAlreadyExists
			}
		}

		// Return any other unforeseen database errors (e.g., connection issues)
		return nil, err
	}

	// 4. Return user on successful creation
	return &user, nil
}

func (uR *UserRepo) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {

	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	user, err := gorm.G[models.User](uR.Database).Where("email = ?", email).First(ctx)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}

		return nil, fmt.Errorf("Something went wrongr")
	}
	return &user, nil

}
