package repository

import "ocbc/internal/module/auth/domain"

type UserRepository interface {
	Login(email, password string) error
	Register(data *domain.User) error
	FindByEmail(email string) (*domain.User, error)
}
