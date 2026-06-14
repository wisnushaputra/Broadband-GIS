package repositories

import (
	"broadband-gis/internal/models"
)

type UserRepository interface {
	FindByUsername(username string) (*models.User, error)
	FindByID(id uint) (*models.User, error)
	Create(user *models.User) error
	Update(user *models.User) error
	Delete(id uint) error
	List() ([]models.User, error)
}

type userRepository struct{}

func NewUserRepository() UserRepository {
	return &userRepository{}
}

func (r *userRepository) FindByUsername(username string) (*models.User, error) {
	var user models.User
	err := DB.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	err := DB.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Create(user *models.User) error {
	return DB.Create(user).Error
}

func (r *userRepository) Update(user *models.User) error {
	return DB.Save(user).Error
}

func (r *userRepository) Delete(id uint) error {
	return DB.Delete(&models.User{}, id).Error
}

func (r *userRepository) List() ([]models.User, error) {
	var users []models.User
	err := DB.Find(&users).Error
	return users, err
}
