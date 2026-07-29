package services

import (
	"errors"

	"noc-dashboard-api/models"
	"noc-dashboard-api/repository"
	"noc-dashboard-api/utils"
)

type AuthService struct {
	repo *repository.UserRepository
}

func NewAuthService() *AuthService {
	return &AuthService{
		repo: repository.NewUserRepository(),
	}
}

func (s *AuthService) Login(username, password string) (*models.User, string, error) {

	user, err := s.repo.FindByUsername(username)

	if err != nil {
		return nil, "", errors.New("username/password salah")
	}

	if !utils.CheckPassword(password, user.Password) {
		return nil, "", errors.New("username/password salah")
	}

	token, err := utils.GenerateJWT(
		user.ID,
		user.Username,
		user.Role,
	)

	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}
