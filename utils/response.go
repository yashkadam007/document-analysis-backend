package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    string `json:"code,omitempty"`
}

type SuccessResponse struct {
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}

func RespondWithError(c *gin.Context, statusCode int, err error, message string) {
	response := ErrorResponse{
		Error:   err.Error(),
		Message: message,
	}
	c.JSON(statusCode, response)
}

func RespondWithSuccess(c *gin.Context, statusCode int, data interface{}, message string) {
	response := SuccessResponse{
		Data:    data,
		Message: message,
	}
	c.JSON(statusCode, response)
}

func RespondBadRequest(c *gin.Context, err error) {
	RespondWithError(c, http.StatusBadRequest, err, "Invalid request")
}

func RespondInternalError(c *gin.Context, err error) {
	RespondWithError(c, http.StatusInternalServerError, err, "Internal server error")
}

func RespondNotFound(c *gin.Context, resource string) {
	response := ErrorResponse{
		Error:   "not_found",
		Message: resource + " not found",
	}
	c.JSON(http.StatusNotFound, response)
}

func RespondUnauthorized(c *gin.Context, message string) {
	response := ErrorResponse{
		Error:   "unauthorized",
		Message: message,
	}
	c.JSON(http.StatusUnauthorized, response)
}
