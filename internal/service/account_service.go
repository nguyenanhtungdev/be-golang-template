package service

import (
	"errors"

	"github.com/google/uuid"
	"github.com/nguyentung/be/internal/model"
	"github.com/nguyentung/be/internal/repository"
	"gorm.io/gorm"
)

type AccountService interface {
	CreateAccount(account *model.Account) error
	CreateAccountWithRole(account *model.Account, role string) error
	GetAccount(id uuid.UUID) (*model.Account, error)
	GetAccountByUsername(username string) (*model.Account, error)
	UpdateAccount(account *model.Account) error
	DeleteAccount(id uuid.UUID) error
}

type accountService struct {
	accountRepo repository.AccountRepository
	roleRepo    repository.RoleRepository
}

func NewAccountService(accountRepo repository.AccountRepository, roleRepo repository.RoleRepository) AccountService {
	return &accountService{
		accountRepo: accountRepo,
		roleRepo:    roleRepo,
	}
}

func (s *accountService) CreateAccountWithRole(account *model.Account, role string) error {
	if account.Username == "" || account.Password == "" {
		return errors.New("username and password are required")
	}

	roleRecord, err := s.roleRepo.GetByName(role)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("role not found")
		}
		return err
	}

	account.RoleID = roleRecord.ID

	existingAccount, err := s.accountRepo.GetByUsername(account.Username)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if existingAccount != nil {
		return errors.New("account with this username already exists")
	}

	account.RoleID = roleRecord.ID

	existingAccount, err = s.accountRepo.GetByUsername(account.Username)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if existingAccount != nil {
		return errors.New("account with this username already exists")
	}

	return s.accountRepo.Create(account)
}

func (s *accountService) CreateAccount(account *model.Account) error {
	if account.Username == "" || account.Password == "" {
		return errors.New("username and password are required")
	}

	existingAccount, err := s.accountRepo.GetByUsername(account.Username)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if existingAccount != nil {
		return errors.New("account with this username already exists")
	}

	return s.accountRepo.Create(account)
}

func (s *accountService) GetAccount(id uuid.UUID) (*model.Account, error) {
	return s.accountRepo.GetByID(id)
}

func (s *accountService) GetAccountByUsername(username string) (*model.Account, error) {
	return s.accountRepo.GetByUsername(username)
}

func (s *accountService) UpdateAccount(account *model.Account) error {
	_, err := s.accountRepo.GetByID(account.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("account not found")
		}
		return err
	}

	return s.accountRepo.Update(account)
}

func (s *accountService) DeleteAccount(id uuid.UUID) error {
	_, err := s.accountRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("account not found")
		}
		return err
	}

	return s.accountRepo.Delete(id)
}
