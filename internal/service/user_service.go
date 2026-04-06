package service

import (
	"errors"
	"errands-backend/internal/auth"
	"errands-backend/internal/model"
	"errands-backend/internal/repository"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	repo *repository.UserRepository
	jwt  *auth.JWT
}

func NewUserService(repo *repository.UserRepository, jwt *auth.JWT) *UserService {
	return &UserService{repo: repo, jwt: jwt}
}

func (s *UserService) Register(phone, password, name, role string) (*model.User, error) {
	phone = strings.TrimSpace(phone)
	name = strings.TrimSpace(name)
	role = strings.TrimSpace(role)
	if err := validatePhone(phone); err != nil {
		return nil, err
	}
	if err := validatePassword(password); err != nil {
		return nil, err
	}
	if err := validateName(name); err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	if role == "" {
		role = model.RoleUser
	}
	if role != model.RoleUser && role != model.RoleCourier {
		return nil, badRequestf("invalid role")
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
	phone = strings.TrimSpace(phone)
	u, err := s.repo.FindByPhone(phone)
	if err != nil {
		return "", nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return "", nil, unauthorizedf("phone or password is incorrect")
	}
	token, err := s.jwt.Sign(u.ID, u.Role)
	return token, u, err
}

func (s *UserService) WXLogin(phone, name string) (string, *model.User, error) {
	phone = strings.TrimSpace(phone)
	name = strings.TrimSpace(name)
	if err := validatePhone(phone); err != nil {
		return "", nil, err
	}
	if name == "" {
		name = "微信用户"
	}
	u, err := s.repo.FindByPhone(phone)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil, err
		}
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

func (s *UserService) UpdateProfile(id uint, name, avatarURL string) (*model.User, error) {
	u, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	avatarURL = strings.TrimSpace(avatarURL)
	if err := validateName(name); err != nil {
		return nil, err
	}
	if len(avatarURL) > 255 {
		return nil, badRequestf("avatar_url is too long")
	}
	u.Name = name
	u.AvatarURL = avatarURL
	if err := s.repo.Update(u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *UserService) ChangePassword(id uint, oldPassword, newPassword string) error {
	u, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(oldPassword)); err != nil {
		return badRequestf("old password is incorrect")
	}
	if err := validatePassword(newPassword); err != nil {
		return err
	}
	if oldPassword == newPassword {
		return badRequestf("new password must be different")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.repo.UpdatePassword(id, string(hash))
}

func (s *UserService) RefreshToken(token string) (string, *model.User, error) {
	claims, err := s.jwt.Parse(token)
	if err != nil {
		return "", nil, model.ErrUnauthorized
	}
	u, err := s.repo.FindByID(claims.UserID)
	if err != nil {
		return "", nil, err
	}
	newToken, err := s.jwt.Sign(u.ID, u.Role)
	if err != nil {
		return "", nil, err
	}
	return newToken, u, nil
}

func validatePhone(phone string) error {
	if len(phone) < 6 || len(phone) > 20 {
		return badRequestf("phone must be 6-20 characters")
	}
	return nil
}

func validatePassword(password string) error {
	if len(password) < 6 || len(password) > 64 {
		return badRequestf("password must be 6-64 characters")
	}
	return nil
}

func validateName(name string) error {
	if name == "" {
		return badRequestf("name is required")
	}
	if len(name) > 100 {
		return badRequestf("name is too long")
	}
	return nil
}
