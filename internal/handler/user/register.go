package user

import (
	userdto "github.com/aabbuukkaarr8/tshoroyNet/internal/handler/user/dto"
	"github.com/aabbuukkaarr8/tshoroyNet/pkg/validator"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"net/http"
)

func (h *Handler) Register(c *gin.Context) {
	var req userdto.CreateUser
	var res userdto.ResponseUser

	err := validator.BindJSON(&req, c.Request)
	if err != nil {
		if err != nil {
			logrus.WithError(err).Warn("[Validator] Invalid JSON")
			c.JSON(http.StatusBadRequest, gin.H{"error": "неверные входные данные"})
			return
		}
	}
	reqSrv := req.ToSrv()
	srvUser, err := h.service.Register(c.Request.Context(), reqSrv)
	if err != nil {
		logrus.WithError(err).Error("[Register] Service error")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	res.FillFromService(srvUser)
	c.JSON(http.StatusCreated, res)
}
