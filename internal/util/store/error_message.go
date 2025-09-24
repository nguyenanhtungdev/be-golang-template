package store

// Error Messages Constants
const (
	// Common errors
	ErrInvalidRequestBody = "Invalid request body"
	ErrInternalServer     = "Internal server error"
	ErrUnauthorized       = "Unauthorized"
	ErrNotFound           = "Not found"
	ErrForbidden          = "Forbidden"
	ErrConflict           = "Conflict"

	// Authentication errors
	ErrInvalidCredentials      = "Invalid credentials"
	ErrAccountInactive         = "Account is inactive"
	ErrUserNotAuthenticated    = "User not authenticated"
	ErrFailedToGenerateToken   = "Failed to generate token"
	ErrFailedToProcessPassword = "Failed to process password"

	// User/Account errors
	ErrFailedToCreateAccount = "Failed to create account"
	ErrFailedToCreateUser    = "Failed to create user profile"
	ErrAccountNotFound       = "Account not found"
	ErrUserProfileNotFound   = "User profile not found"

	// Success messages
	MsgUserRegisteredSuccess = "User registered successfully"
	MsgLoginSuccess          = "Login successful"
	MsgUserProfileRetrieved  = "User profile retrieved successfully"
	MsgUserCreatedSuccess    = "User created successfully"
	MsgUserUpdatedSuccess    = "User updated successfully"
	MsgUserDeletedSuccess    = "User deleted successfully"
)

// Error Codes Constants
const (
	CodeInvalidCredentials = "invalid_credentials"
	CodeAccountInactive    = "account_inactive"
	CodeNotAuthenticated   = "not_authenticated"
	CodeProfileNotFound    = "profile_not_found"
	CodeAccountNotFound    = "account_not_found"
	CodeValidationFailed   = "validation_failed"
	CodeDuplicateEntry     = "duplicate_entry"
)
