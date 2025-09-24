package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/nguyentung/be/internal/model"
	"github.com/nguyentung/be/internal/service"
	"github.com/nguyentung/be/internal/util/store"
)

type UserController struct {
	userService    service.UserService
	accountService service.AccountService
	validator      *validator.Validate
}

func NewUserController(userService service.UserService, accountService service.AccountService) *UserController {
	return &UserController{
		userService:    userService,
		accountService: accountService,
		validator:      validator.New(),
	}
}

func (uc *UserController) CreateUser(c *gin.Context) {
	type CreateUserRequest struct {
		AccountID   *uuid.UUID `json:"account_id,omitempty"`
		Email       string     `json:"email,omitempty"`
		FirstName   string     `json:"first_name"`
		LastName    string     `json:"last_name"`
		Phone       string     `json:"phone"`
		DateOfBirth string     `json:"date_of_birth"`
		Gender      string     `json:"gender"`
		Address     string     `json:"address"`
		City        string     `json:"city"`
		Country     string     `json:"country"`
		PostalCode  string     `json:"postal_code"`
		AvatarURL   string     `json:"avatar_url"`
	}

	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		store.BadRequest(c, store.ErrInvalidRequestBody, err.Error())
		return
	}

	if err := uc.validator.Struct(&req); err != nil {
		store.BadRequest(c, "Validation failed", err.Error())
		return
	}

	user := model.User{
		AccountID:   req.AccountID,
		Email:       req.Email,
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		Phone:       req.Phone,
		DateOfBirth: req.DateOfBirth,
		Gender:      req.Gender,
		Address:     req.Address,
		City:        req.City,
		Country:     req.Country,
		PostalCode:  req.PostalCode,
		AvatarURL:   req.AvatarURL,
	}

	if err := uc.userService.CreateUser(&user); err != nil {
		store.InternalServerError(c, store.ErrFailedToCreateUser, err.Error())
		return
	}
	store.Created(c, store.MsgUserCreatedSuccess, user)
}

func (uc *UserController) GetUser(c *gin.Context) {
	idParam := c.Param("id")
	userID, err := uuid.Parse(idParam)
	if err != nil {
		store.BadRequest(c, "Invalid user ID", err.Error())
		return
	}

	user, err := uc.userService.GetUser(userID)
	if err != nil {
		store.NotFound(c, store.ErrUserProfileNotFound, err.Error())
		return
	}

	store.OK(c, "User retrieved successfully", user)
}

func (uc *UserController) GetUsers(c *gin.Context) {
	limitParam := c.DefaultQuery("limit", "10")
	offsetParam := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitParam)
	if err != nil || limit <= 0 {
		limit = 10
	}

	offset, err := strconv.Atoi(offsetParam)
	if err != nil || offset < 0 {
		offset = 0
	}

	users, total, err := uc.userService.GetUsers(limit, offset)
	if err != nil {
		store.InternalServerError(c, "Failed to get users", err.Error())
		return
	}

	store.RespondWithPagination(c, http.StatusOK, "Users retrieved successfully", users, total, limit, offset)
}

func (uc *UserController) UpdateUser(c *gin.Context) {
	idParam := c.Param("id")
	userID, err := uuid.Parse(idParam)
	if err != nil {
		store.BadRequest(c, "Invalid user ID", err.Error())
		return
	}

	type UpdateUserRequest struct {
		Email       string `json:"email" validate:"required,email"`
		FirstName   string `json:"first_name" validate:"required,min=1,max=100"`
		LastName    string `json:"last_name" validate:"required,min=1,max=100"`
		Phone       string `json:"phone"`
		DateOfBirth string `json:"date_of_birth"`
		Gender      string `json:"gender"`
		Address     string `json:"address"`
		City        string `json:"city"`
		Country     string `json:"country"`
		PostalCode  string `json:"postal_code"`
		AvatarURL   string `json:"avatar_url"`
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		store.BadRequest(c, store.ErrInvalidRequestBody, err.Error())
		return
	}

	if err := uc.validator.Struct(&req); err != nil {
		store.BadRequest(c, "Validation failed", err.Error())
		return
	}

	existingUser, err := uc.userService.GetUser(userID)
	if err != nil {
		store.NotFound(c, store.ErrUserProfileNotFound, err.Error())
		return
	}

	user := model.User{
		BaseModel:   existingUser.BaseModel,
		AccountID:   existingUser.AccountID,
		Email:       req.Email,
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		Phone:       req.Phone,
		DateOfBirth: req.DateOfBirth,
		Gender:      req.Gender,
		Address:     req.Address,
		City:        req.City,
		Country:     req.Country,
		PostalCode:  req.PostalCode,
		AvatarURL:   req.AvatarURL,
	}
	user.ID = userID

	if err := uc.userService.UpdateUser(&user); err != nil {
		store.InternalServerError(c, "Failed to update user", err.Error())
		return
	}
	store.OK(c, store.MsgUserUpdatedSuccess, user)
}

func (uc *UserController) DeleteUser(c *gin.Context) {
	idParam := c.Param("id")
	userID, err := uuid.Parse(idParam)
	if err != nil {
		store.BadRequest(c, "Invalid user ID", err.Error())
		return
	}

	if err := uc.userService.DeleteUser(userID); err != nil {
		store.InternalServerError(c, "Failed to delete user", err.Error())
		return
	}

	store.OK(c, store.MsgUserDeletedSuccess, nil)
}
