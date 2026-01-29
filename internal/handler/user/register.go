package user

import (
	"errors"
	"github.com/aabbuukkaarr8/tshoroyNet/internal/api"
	"github.com/aabbuukkaarr8/tshoroyNet/internal/store"
	"github.com/sirupsen/logrus"
	"net/http"

	userdto "github.com/aabbuukkaarr8/tshoroyNet/internal/handler/user/dto"
	"github.com/aabbuukkaarr8/tshoroyNet/pkg/validator"
	"github.com/gin-gonic/gin"
)

func (h *Handler) Register(c *gin.Context) {
	var req userdto.CreateUser
	var res userdto.ResponseUser

	err := validator.BindJSON(&req, c.Request)
	if err != nil {
		api.SendError(c, http.StatusUnprocessableEntity, api.Error{
			Code:    "VALIDATION_ERROR",
			Message: err.Error(),
		})
		return
	}
	reqSrv := req.ToSrv()
	srvUser, err := h.service.Register(c.Request.Context(), reqSrv)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrDuplicateKey):
			logrus.WithError(err).Error("[Register] Service error")
			api.SendError(c, http.StatusConflict, api.Error{
				Code:    "EMAIL_EXISTS",
				Message: err.Error(),
			})
		default:
			api.SendError(c, http.StatusBadRequest, api.Error{
				Code:    "SERVER_ERROR",
				Message: err.Error(),
			})
		}

	}
	res.FillFromService(srvUser)
	c.JSON(http.StatusCreated, res)
}
