package service

import (
	"errors"

	"github.com/google/uuid"
	"github.com/nguyentung/be/internal/model"
	"github.com/nguyentung/be/internal/repository"
	"gorm.io/gorm"
)

type RoleService interface {
	CreateRole(role *model.Role) error
	GetRole(id uuid.UUID) (*model.Role, error)
	GetRoleByName(name string) (*model.Role, error)
	GetRoles(limit, offset int) ([]*model.Role, int64, error)
	UpdateRole(role *model.Role) error
	DeleteRole(id uuid.UUID) error
}

type roleService struct {
	roleRepo repository.RoleRepository
}

func NewRoleService(roleRepo repository.RoleRepository) RoleService {
	return &roleService{
		roleRepo: roleRepo,
	}
}

func (s *roleService) CreateRole(role *model.Role) error {
	// Validate required fields
	if role.Name == "" {
		return errors.New("role name is required")
	}

	// Check if role with name already exists
	existingRole, err := s.roleRepo.GetByName(role.Name)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if existingRole != nil {
		return errors.New("role with this name already exists")
	}

	return s.roleRepo.Create(role)
}

func (s *roleService) GetRole(id uuid.UUID) (*model.Role, error) {
	return s.roleRepo.GetByID(id)
}

func (s *roleService) GetRoleByName(name string) (*model.Role, error) {
	return s.roleRepo.GetByName(name)
}

func (s *roleService) GetRoles(limit, offset int) ([]*model.Role, int64, error) {
	roles, err := s.roleRepo.GetAll(limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.roleRepo.Count()
	if err != nil {
		return nil, 0, err
	}

	return roles, total, nil
}

func (s *roleService) UpdateRole(role *model.Role) error {
	// Validate required fields
	if role.Name == "" {
		return errors.New("role name is required")
	}

	// Check if role exists
	_, err := s.roleRepo.GetByID(role.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("role not found")
		}
		return err
	}

	return s.roleRepo.Update(role)
}

func (s *roleService) DeleteRole(id uuid.UUID) error {
	// Check if role exists
	_, err := s.roleRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("role not found")
		}
		return err
	}

	return s.roleRepo.Delete(id)
}
