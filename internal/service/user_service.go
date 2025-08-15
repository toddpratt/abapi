package service

import (
	"errors"

	"abapi/internal/model"
	"abapi/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo *repository.UserRepo
}

func NewUserService(repo *repository.UserRepo) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) ValidateCredentials(username, password string) bool {
	user, err := s.repo.GetByUsername(username)
	if err != nil {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) == nil
}

func (s *UserService) RegisterUser(username, password string) error {
	// Check if username already exists
	_, err := s.repo.GetByUsername(username)
	if err == nil {
		return errors.New("username already exists")
	}

	// Hash password
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// Save user
	return s.repo.Create(&model.User{
		Username: username,
		Password: string(hashed),
	})
}
