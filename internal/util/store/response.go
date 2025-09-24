package store

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type BaseResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Token   string      `json:"token,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

type PaginatedResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Total   int64       `json:"total"`
	Limit   int         `json:"limit"`
	Offset  int         `json:"offset"`
	Error   interface{} `json:"error,omitempty"`
}

func RespondWithError(c *gin.Context, statusCode int, message string, err interface{}) {
	c.JSON(statusCode, BaseResponse{
		Success: false,
		Message: message,
		Error:   err,
	})
}

func RespondWithSuccess(c *gin.Context, statusCode int, message string, data interface{}, token ...string) {
	response := BaseResponse{
		Success: true,
		Message: message,
		Data:    data,
	}
	if len(token) > 0 {
		response.Token = token[0]
	}
	c.JSON(statusCode, response)
}

// BadRequest - 400
func BadRequest(c *gin.Context, message string, err interface{}) {
	RespondWithError(c, http.StatusBadRequest, message, err)
}

// Unauthorized - 401
func Unauthorized(c *gin.Context, message string, err interface{}) {
	RespondWithError(c, http.StatusUnauthorized, message, err)
}

// Forbidden - 403
func Forbidden(c *gin.Context, message string, err interface{}) {
	RespondWithError(c, http.StatusForbidden, message, err)
}

// NotFound - 404
func NotFound(c *gin.Context, message string, err interface{}) {
	RespondWithError(c, http.StatusNotFound, message, err)
}

// Conflict - 409
func Conflict(c *gin.Context, message string, err interface{}) {
	RespondWithError(c, http.StatusConflict, message, err)
}

// InternalServerError - 500
func InternalServerError(c *gin.Context, message string, err interface{}) {
	RespondWithError(c, http.StatusInternalServerError, message, err)
}

// OK - 200
func OK(c *gin.Context, message string, data interface{}, token ...string) {
	RespondWithSuccess(c, http.StatusOK, message, data, token...)
}

// Created - 201
func Created(c *gin.Context, message string, data interface{}) {
	RespondWithSuccess(c, http.StatusCreated, message, data)
}

// RespondWithPagination
func RespondWithPagination(c *gin.Context, statusCode int, message string, data interface{}, total int64, limit, offset int) {
	c.JSON(statusCode, PaginatedResponse{
		Success: true,
		Message: message,
		Data:    data,
		Total:   total,
		Limit:   limit,
		Offset:  offset,
	})
}
