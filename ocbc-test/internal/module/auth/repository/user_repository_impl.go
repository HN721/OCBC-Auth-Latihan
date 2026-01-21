package repository

import (
	"fmt"
	"ocbc/internal/module/auth/domain"

	"golang.org/x/crypto/bcrypt"
)

type userRepository struct {
	key string
}

var Data []domain.User

func NewUserRepository(key string) *userRepository {
	return &userRepository{key: key}
}
func (h *userRepository) Register(data *domain.User) error {
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(data.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}
	datas := domain.User{
		Username: data.Username,
		Email:    data.Email,
		Password: string(hashedPassword),
	}
	Data = append(Data, *&datas)
	return nil
}
func (h *userRepository) Login(email, password string) error {
	for _, user := range Data {
		if user.Email == email {
			err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
			if err != nil {
				return fmt.Errorf("Invalid Password")
			}
			return nil
		}

	}
	return fmt.Errorf("email not found")

}
func (r *userRepository) FindByEmail(email string) (*domain.User, error) {
	for _, user := range Data {
		if user.Email == email {
			return &user, nil
		}
	}
	return nil, fmt.Errorf("user not found")
}
