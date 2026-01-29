package user

import (
	"net/http"

	userdto "github.com/aabbuukkaarr8/tshoroyNet/internal/handler/user/dto"
	"github.com/aabbuukkaarr8/tshoroyNet/internal/middleware"
	"github.com/aabbuukkaarr8/tshoroyNet/pkg/validator"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (h *Handler) Register(c *gin.Context) {
	var req userdto.CreateUser
	var res userdto.ResponseUser

	err := validator.BindJSON(&req, c.Request)
	if err != nil {
		c.Error(middleware.ErrInvalidInput)
		return
	}
	reqSrv := req.ToSrv()
	srvUser, err := h.service.Register(c.Request.Context(), reqSrv)
	if err != nil {
		logrus.WithError(err).Error("[Register] Service error")
		c.Error(err)
		return
	}
	res.FillFromService(srvUser)
	c.JSON(http.StatusCreated, res)
}
