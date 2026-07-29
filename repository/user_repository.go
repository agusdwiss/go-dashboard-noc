package repository

import (
	"noc-dashboard-api/config"
	"noc-dashboard-api/models"
)

type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) FindByUsername(username string) (*models.User, error) {

	var user models.User

	err := config.DB.
		Where("username = ?", username).
		First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) FindByID(id uint) (*models.User, error) {

	var user models.User

	err := config.DB.First(&user, id).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) Create(user *models.User) error {
	return config.DB.Create(user).Error
}

func (r *UserRepository) Update(user *models.User) error {
	return config.DB.Save(user).Error
}
