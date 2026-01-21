package usecase

import (
	"fmt"
	"ocbc/internal/module/auth/domain"
	"ocbc/internal/module/auth/repository"
)

type AuthUseCase interface {
	Register(username, email, password string) error
	Login(email, password string) error
}
type authUsecase struct {
	repo repository.UserRepository
}

func NewAuthUsecase(repo repository.UserRepository) AuthUseCase {
	return &authUsecase{repo: repo}
}

func (u *authUsecase) Register(username, email, password string) error {
	_, err := u.repo.FindByEmail(email)
	if err == nil {
		return fmt.Errorf("email already registered")
	}
	user := &domain.User{
		Username: username,
		Email:    email,
		Password: password,
	}
	return u.repo.Register(user)
}
func (u *authUsecase) Login(email, password string) error {
	return u.repo.Login(email, password)
}
