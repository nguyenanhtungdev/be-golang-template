package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BaseModel struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:uuid_generate_v4()"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Role model
type Role struct {
	BaseModel
	Name        string `json:"name" gorm:"type:text;uniqueIndex;not null" validate:"required"`
	Description string `json:"description" gorm:"type:text"`
	Permissions string `json:"permissions" gorm:"type:text"`
	IsActive    bool   `json:"is_active" gorm:"default:true"`
}

func (Role) TableName() string {
	return "roles"
}

// Account model
type Account struct {
	BaseModel
	Username    string     `json:"username" gorm:"type:text;uniqueIndex;not null" validate:"required,min=3,max=100"`
	Password    string     `json:"-" gorm:"type:text;not null"`
	RoleID      uuid.UUID  `json:"role_id" gorm:"type:uuid;not null"`
	Role        *Role      `json:"role,omitempty" gorm:"foreignKey:RoleID;constraint:OnDelete:RESTRICT"`
	IsActive    bool       `json:"is_active" gorm:"default:true"`
	IsVerified  bool       `json:"is_verified" gorm:"default:false"`
	LastLoginAt *time.Time `json:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at" gorm:"autoCreateTime"`
	RoleName    string     `json:"role_name" gorm:"type:text;not null"`
}

func (Account) TableName() string {
	return "accounts"
}

type User struct {
	BaseModel
	AccountID   *uuid.UUID `json:"account_id,omitempty" gorm:"type:uuid;uniqueIndex"`
	Account     *Account   `json:"account,omitempty" gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE"`
	Email       string     `json:"email" gorm:"type:text;uniqueIndex;not null" validate:"required,email"`
	FirstName   string     `json:"first_name" gorm:"type:text;not null" validate:"required,min=1,max=100"`
	LastName    string     `json:"last_name" gorm:"type:text;not null" validate:"required,min=1,max=100"`
	FullName    string     `json:"full_name" gorm:"type:text;generated;->"`
	Phone       string     `json:"phone" gorm:"type:text"`
	DateOfBirth string     `json:"date_of_birth" gorm:"type:text"`
	Gender      string     `json:"gender" gorm:"type:text"`
	Address     string     `json:"address" gorm:"type:text"`
	City        string     `json:"city" gorm:"type:text"`
	Country     string     `json:"country" gorm:"type:text"`
	PostalCode  string     `json:"postal_code" gorm:"type:text"`
	AvatarURL   string     `json:"avatar_url" gorm:"type:text"`
	CreatedAt   time.Time  `json:"created_at" gorm:"autoCreateTime"`
}

func (User) TableName() string {
	return "users"
}

// BeforeCreate hook
func (u *User) BeforeCreate(tx *gorm.DB) error {
	// Add any pre-creation logic here
	return nil
}

// BeforeUpdate hook
func (u *User) BeforeUpdate(tx *gorm.DB) error {
	// Add any pre-update logic here
	return nil
}

// AfterFind hook - can be used to populate computed fields
func (u *User) AfterFind(tx *gorm.DB) error {
	// FullName is auto-generated in DB, but we can also set it here if needed
	return nil
}
