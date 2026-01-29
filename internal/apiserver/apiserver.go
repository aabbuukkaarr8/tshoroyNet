package apiserver

import (
	"github.com/aabbuukkaarr8/tshoroyNet/internal/middleware"
	"net/http"

	"github.com/aabbuukkaarr8/tshoroyNet/internal/handler/user"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type APIServer struct {
	config *Config
	logger *logrus.Logger
	router *gin.Engine
}

func New(config *Config) *APIServer {
	logger := logrus.New()
	logger.SetLevel(logrus.DebugLevel)
	return &APIServer{
		config: config,
		logger: logger,
		router: gin.Default(),
	}

}

func (s *APIServer) Run() error {
	if err := s.configLogger(); err != nil {
		return err
	}
	s.logger.Info("Starting API server")
	return http.ListenAndServe(s.config.BindAddr, s.router)

}

func (s *APIServer) configLogger() error {
	level, err := logrus.ParseLevel(s.config.LogLevel)
	if err != nil {
		return err
	}
	s.logger.SetLevel(level)
	return nil
}

func (s *APIServer) ConfigureRouter(userHandler *user.Handler) {
	s.router.Use(middleware.ErrorHandler())
	s.router.POST("/api/user/register", userHandler.Register)
}

func (s *APIServer) GetRouter() *gin.Engine {
	return s.router
}

func (s *APIServer) GetLogger() *logrus.Logger {
	return s.logger
}
