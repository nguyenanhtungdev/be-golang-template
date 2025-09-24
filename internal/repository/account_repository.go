package repository

import (
	"github.com/google/uuid"
	"github.com/nguyentung/be/internal/model"
	"gorm.io/gorm"
)

type AccountRepository interface {
	Create(account *model.Account) error
	GetByID(id uuid.UUID) (*model.Account, error)
	GetByEmail(email string) (*model.Account, error)
	GetByUsername(username string) (*model.Account, error)
	GetAll(limit, offset int) ([]*model.Account, error)
	Update(account *model.Account) error
	Delete(id uuid.UUID) error
	Count() (int64, error)
}

type accountRepository struct {
	db *gorm.DB
}

func NewAccountRepository(db *gorm.DB) AccountRepository {
	return &accountRepository{db: db}
}

func (r *accountRepository) Create(account *model.Account) error {
	return r.db.Create(account).Error
}

func (r *accountRepository) GetByID(id uuid.UUID) (*model.Account, error) {
	var account model.Account
	err := r.db.Preload("Role").First(&account, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (r *accountRepository) GetByEmail(email string) (*model.Account, error) {
	var account model.Account
	err := r.db.Preload("Role").Where("email = ?", email).First(&account).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (r *accountRepository) GetByUsername(username string) (*model.Account, error) {
	var account model.Account
	err := r.db.Preload("Role").Where("username = ?", username).First(&account).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (r *accountRepository) GetAll(limit, offset int) ([]*model.Account, error) {
	var accounts []*model.Account
	err := r.db.Preload("Role").Limit(limit).Offset(offset).Find(&accounts).Error
	return accounts, err
}

func (r *accountRepository) Update(account *model.Account) error {
	return r.db.Save(account).Error
}

func (r *accountRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Account{}, "id = ?", id).Error
}

func (r *accountRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.Account{}).Count(&count).Error
	return count, err
}
