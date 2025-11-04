package middleware

import (
	"hunitara-backend/models"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorHandler middleware handles panics and errors
func ErrorHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic recovered: %v", err)
				
				ctx.JSON(http.StatusInternalServerError, models.ErrorResponse(
					"Internal server error",
					"An unexpected error occurred",
				))
				ctx.Abort()
			}
		}()

		ctx.Next()

		// Check for errors in context
		if len(ctx.Errors) > 0 {
			err := ctx.Errors.Last()
			log.Printf("Request error: %v", err)
			
			// If response not already written
			if !ctx.Writer.Written() {
				ctx.JSON(http.StatusInternalServerError, models.ErrorResponse(
					"Request failed",
					err.Error(),
				))
			}
		}
	}
}

// Logger middleware for request logging
func Logger() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Log request
		log.Printf("[%s] %s %s", ctx.Request.Method, ctx.Request.URL.Path, ctx.ClientIP())
		
		ctx.Next()
		
		// Log response status
		log.Printf("[%s] %s - Status: %d", ctx.Request.Method, ctx.Request.URL.Path, ctx.Writer.Status())
	}
}