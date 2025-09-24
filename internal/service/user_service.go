package service

import (
	"errors"

	"github.com/google/uuid"
	"github.com/nguyentung/be/internal/model"
	"github.com/nguyentung/be/internal/repository"
	"gorm.io/gorm"
)

type UserService interface {
	CreateUser(user *model.User) error
	GetUser(id uuid.UUID) (*model.User, error)
	GetUserByUserName(username string) (*model.User, error)
	GetUserByAccountID(accountID uuid.UUID) (*model.User, error)
	GetUsers(limit, offset int) ([]*model.User, int64, error)
	UpdateUser(user *model.User) error
	DeleteUser(id uuid.UUID) error
	GetUserByEmail(email string) (*model.User, error)
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

func (s *userService) CreateUser(user *model.User) error {
	// Validate required fields
	if user.FirstName == "" || user.LastName == "" {
		return errors.New("first name and last name are required")
	}

	if user.Email == "" {
		return errors.New("email is required")
	}

	// Check if user with email already exists
	existingUser, err := s.userRepo.GetByEmail(user.Email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if existingUser != nil {
		return errors.New("user with this email already exists")
	}

	// Check if user with account ID already exists (if account ID is provided)
	if user.AccountID != nil && *user.AccountID != uuid.Nil {
		existingUser, err := s.userRepo.GetByAccountID(*user.AccountID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if existingUser != nil {
			return errors.New("user with this account already exists")
		}
	}

	return s.userRepo.Create(user)
}

func (s *userService) GetUser(id uuid.UUID) (*model.User, error) {
	return s.userRepo.GetByID(id)
}

func (s *userService) GetUserByUserName(username string) (*model.User, error) {
	return s.userRepo.GetByUserName(username)
}

func (s *userService) GetUserByAccountID(accountID uuid.UUID) (*model.User, error) {
	return s.userRepo.GetByAccountID(accountID)
}

func (s *userService) GetUserByEmail(email string) (*model.User, error) {
	return s.userRepo.GetByEmail(email)
}

func (s *userService) GetUsers(limit, offset int) ([]*model.User, int64, error) {
	users, err := s.userRepo.GetAll(limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.userRepo.Count()
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (s *userService) UpdateUser(user *model.User) error {
	// Validate required fields
	if user.FirstName == "" || user.LastName == "" {
		return errors.New("first name and last name are required")
	}

	// Check if user exists
	_, err := s.userRepo.GetByID(user.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return err
	}

	return s.userRepo.Update(user)
}

func (s *userService) DeleteUser(id uuid.UUID) error {
	// Check if user exists
	_, err := s.userRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return err
	}

	return s.userRepo.Delete(id)
}
