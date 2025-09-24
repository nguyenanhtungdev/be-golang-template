package repository

import (
	"github.com/google/uuid"
	"github.com/nguyentung/be/internal/model"
	"gorm.io/gorm"
)

type RoleRepository interface {
	Create(role *model.Role) error
	GetByID(id uuid.UUID) (*model.Role, error)
	GetByName(name string) (*model.Role, error)
	GetAll(limit, offset int) ([]*model.Role, error)
	Update(role *model.Role) error
	Delete(id uuid.UUID) error
	Count() (int64, error)
}

type roleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) Create(role *model.Role) error {
	return r.db.Create(role).Error
}

func (r *roleRepository) GetByID(id uuid.UUID) (*model.Role, error) {
	var role model.Role
	err := r.db.First(&role, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) GetByName(name string) (*model.Role, error) {
	var role model.Role
	err := r.db.Where("name = ?", name).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) GetAll(limit, offset int) ([]*model.Role, error) {
	var roles []*model.Role
	err := r.db.Limit(limit).Offset(offset).Find(&roles).Error
	return roles, err
}

func (r *roleRepository) Update(role *model.Role) error {
	return r.db.Save(role).Error
}

func (r *roleRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Role{}, "id = ?", id).Error
}

func (r *roleRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.Role{}).Count(&count).Error
	return count, err
}
