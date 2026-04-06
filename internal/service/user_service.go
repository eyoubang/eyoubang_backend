package service

import (
	"errands-backend/internal/auth"
	"errands-backend/internal/model"
	"errands-backend/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo *repository.UserRepository
	jwt  *auth.JWT
}

func NewUserService(repo *repository.UserRepository, jwt *auth.JWT) *UserService {
	return &UserService{repo: repo, jwt: jwt}
}

func (s *UserService) Register(phone, password, name, role string) (*model.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	if role == "" {
		role = model.RoleUser
	}
	u := &model.User{
		Phone:    phone,
		Password: string(hash),
		Name:     name,
		Role:     role,
	}
	if err := s.repo.Create(u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *UserService) Login(phone, password string) (string, *model.User, error) {
	u, err := s.repo.FindByPhone(phone)
	if err != nil {
		return "", nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return "", nil, err
	}
	token, err := s.jwt.Sign(u.ID, u.Role)
	return token, u, err
}

func (s *UserService) WXLogin(phone, name string) (string, *model.User, error) {
	u, err := s.repo.FindByPhone(phone)
	if err != nil {
		// Not found, create
		u = &model.User{
			Phone: phone,
			Name:  name,
			Role:  model.RoleUser,
		}
		if err := s.repo.Create(u); err != nil {
			return "", nil, err
		}
	}
	token, err := s.jwt.Sign(u.ID, u.Role)
	return token, u, err
}

func (s *UserService) GetProfile(id uint) (*model.User, error) {
	return s.repo.FindByID(id)
}
