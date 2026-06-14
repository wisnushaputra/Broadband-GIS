package services

import (
	"errors"

	"broadband-gis/internal/models"
	"broadband-gis/internal/repositories"

	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	CreateUser(req CreateUserRequest) (*models.User, error)
	// Add Update, Delete, List later if required
}

type CreateUserRequest struct {
	Name     string
	Email    string
	Username string
	Password string
	Role     string
}

type userService struct {
	userRepo repositories.UserRepository
}

func NewUserService(userRepo repositories.UserRepository) UserService {
	return &userService{userRepo}
}

func (s *userService) CreateUser(req CreateUserRequest) (*models.User, error) {
	// Hash password
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:         req.Name,
		Email:        req.Email,
		Username:     req.Username,
		PasswordHash: string(hashed),
		Role:         req.Role,
		IsActive:     true,
	}

	err = s.userRepo.Create(user)
	if err != nil {
		return nil, errors.New("failed to create user, possibly duplicate username or email")
	}

	return user, nil
}
