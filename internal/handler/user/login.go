package user

import (
	"errors"
	"github.com/aabbuukkaarr8/tshoroyNet/internal/api"
	userdto "github.com/aabbuukkaarr8/tshoroyNet/internal/handler/user/dto"
	"github.com/aabbuukkaarr8/tshoroyNet/internal/store"
	"github.com/aabbuukkaarr8/tshoroyNet/pkg/validator"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"net/http"
)

func (h *Handler) Login(c *gin.Context) {
	var req userdto.LoginRequest
	err := validator.BindJSON(&req, c.Request)
	if err != nil {
		logrus.WithError(err).Error("[Login] Validation Error", err)
		api.SendError(c, http.StatusUnprocessableEntity, api.Error{
			Code:    "VALIDATION_ERROR",
			Message: "Validation Error",
		})
		return
	}

	token, err := h.service.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		logrus.WithError(err).Error("[Login] Service Login Error ", err)
		switch {
		case errors.Is(err, store.ErrNotFound):
			api.SendError(c, http.StatusNotFound, api.Error{
				Code:    "USER_NOT_FOUND",
				Message: "Пользователь с таким email - не зарегистрирован",
			})
		default:
			api.SendError(c, http.StatusBadRequest, api.Error{
				Code:    "SERVER_ERROR",
				Message: err.Error(),
			})
		}
	}
	api.SendOk(c, token)
}
