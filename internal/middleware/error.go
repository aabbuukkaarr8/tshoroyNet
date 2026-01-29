package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/aabbuukkaarr8/tshoroyNet/internal/store"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var (
	ErrEmailTaken   = errors.New("email already exists")
	ErrInvalidInput = errors.New("invalid input")
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next() // выполняем handler

		// Обрабатываем все ошибки из c.Errors
		if len(c.Errors) > 0 {
			err := c.Errors.Last()

			// Определяем статус и сообщение
			status := http.StatusInternalServerError
			message := err.Err.Error()

			if errors.Is(err.Err, store.ErrDuplicateKey) {
				status = http.StatusConflict
				// Проверяем, что это ошибка email (по содержимому сообщения)
				errMsg := err.Err.Error()
				if strings.Contains(errMsg, "email") || strings.Contains(errMsg, "users_email_key") {
					message = ErrEmailTaken.Error()
				}
			} else if errors.Is(err.Err, ErrInvalidInput) {
				status = http.StatusBadRequest
				message = ErrInvalidInput.Error()
			}

			logrus.WithError(err.Err).Error("[API Error]")
			c.JSON(status, gin.H{"error": message})
		}
	}
}
