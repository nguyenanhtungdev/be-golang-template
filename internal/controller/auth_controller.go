package controller

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/nguyentung/be/internal/middleware"
	"github.com/nguyentung/be/internal/model"
	"github.com/nguyentung/be/internal/service"
	"github.com/nguyentung/be/internal/util/store"
)

type AuthController struct {
	accountService service.AccountService
	userService    service.UserService
	jwtMiddleware  *middleware.JWTMiddleware
	jwtExpiration  time.Duration
}

type LoginRequest struct {
	UserName string `json:"username"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Username    string `json:"username"`
	Email       string `json:"email,omitempty"`
	Password    string `json:"password"`
	RoleName    string `json:"role_name,omitempty"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Phone       string `json:"phone,omitempty"`
	Gender      string `json:"gender,omitempty"`
	DateOfBirth string `json:"date_of_birth"`
	Address     string `json:"address,omitempty"`
}

func NewAuthController(accountService service.AccountService, userService service.UserService, jwtMiddleware *middleware.JWTMiddleware, jwtExpiration time.Duration) *AuthController {
	return &AuthController{
		accountService: accountService,
		userService:    userService,
		jwtMiddleware:  jwtMiddleware,
		jwtExpiration:  jwtExpiration,
	}
}

func (ac *AuthController) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		store.BadRequest(c, store.ErrInvalidRequestBody, err.Error())
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		store.InternalServerError(c, store.ErrFailedToProcessPassword, err.Error())
		return
	}

	account := model.Account{
		Username:   req.Username,
		Password:   string(hashedPassword),
		IsActive:   true,
		IsVerified: false,
		RoleName:   req.RoleName,
	}

	if err := ac.accountService.CreateAccountWithRole(&account, req.RoleName); err != nil {
		store.Conflict(c, store.ErrFailedToCreateAccount, err.Error())
		return
	}

	user := model.User{
		AccountID:   &account.ID,
		Email:       req.Email,
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		Gender:      req.Gender,
		Phone:       req.Phone,
		DateOfBirth: req.DateOfBirth,
		Address:     req.Address,
	}

	if err := ac.userService.CreateUser(&user); err != nil {
		store.InternalServerError(c, store.ErrFailedToCreateUser, err.Error())
		return
	}

	account.Password = ""
	accountWithRole, err := ac.accountService.GetAccount(account.ID)
	if err != nil {
		store.InternalServerError(c, "Failed to retrieve account details", err.Error())
		return
	}

	store.Created(c, store.MsgUserRegisteredSuccess, map[string]interface{}{
		"account_id": account.ID,
		"user_id":    user.ID,
		"role":       accountWithRole.Role.Name,
	})
}

func (ac *AuthController) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		store.BadRequest(c, store.ErrInvalidRequestBody, err.Error())
		return
	}

	account, err := ac.accountService.GetAccountByUsername(req.UserName)
	if err != nil {
		store.Unauthorized(c, store.ErrInvalidCredentials, store.CodeInvalidCredentials)
		return
	}

	if !account.IsActive {
		store.Unauthorized(c, store.ErrAccountInactive, store.CodeAccountInactive)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(account.Password), []byte(req.Password)); err != nil {
		store.Unauthorized(c, store.ErrInvalidCredentials, store.CodeInvalidCredentials)
		return
	}

	userProfile, err := ac.userService.GetUserByAccountID(account.ID)
	if err != nil {
		store.InternalServerError(c, store.ErrUserProfileNotFound, store.CodeProfileNotFound)
		return
	}

	token, err := ac.jwtMiddleware.GenerateToken(account.ID, userProfile.Email, ac.jwtExpiration)
	if err != nil {
		store.InternalServerError(c, store.ErrFailedToGenerateToken, err.Error())
		return
	}

	account.Password = ""
	store.OK(c, store.MsgLoginSuccess, map[string]interface{}{
		"user_id":      userProfile.ID,
		"user_name":    userProfile.FullName,
		"avatar_url":   userProfile.AvatarURL,
		"address":      userProfile.Address,
		"phone_number": userProfile.Phone,
		"gender":       userProfile.Gender,
	}, token)
}

func (ac *AuthController) Me(c *gin.Context) {
	accountID, exists := c.Get("account_id")
	if !exists {
		store.Unauthorized(c, store.ErrUserNotAuthenticated, store.CodeNotAuthenticated)
		return
	}

	account, err := ac.accountService.GetAccount(accountID.(uuid.UUID))
	if err != nil {
		store.NotFound(c, store.ErrAccountNotFound, err.Error())
		return
	}

	user, err := ac.userService.GetUserByAccountID(account.ID)
	if err != nil {
		store.NotFound(c, store.ErrUserProfileNotFound, err.Error())
		return
	}

	account.Password = ""

	store.OK(c, store.MsgUserProfileRetrieved, map[string]interface{}{
		"account": account,
		"user":    user,
	})
}
