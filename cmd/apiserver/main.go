package main

import (
	"flag"
	"github.com/BurntSushi/toml"
	"github.com/aabbuukkaarr8/tshoroyNet/internal/apiserver"
	userHandler "github.com/aabbuukkaarr8/tshoroyNet/internal/handler/user"
	userRepo "github.com/aabbuukkaarr8/tshoroyNet/internal/repository/user"
	userSrv "github.com/aabbuukkaarr8/tshoroyNet/internal/service/user"
	"github.com/aabbuukkaarr8/tshoroyNet/internal/store"
	"log"
	"os"
)

var (
	configPath string
)

func init() {
	flag.StringVar(&configPath, "config-path", "configs/apiserver.toml", "path to config file")
}

func main() {
	flag.Parse()
	config := apiserver.NewConfig()
	_, err := toml.DecodeFile(configPath, config)
	if err != nil {
		log.Fatal(err)
	}
	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		config.Store.DatabaseURL = dbURL
	}
	db := store.New()
	err = db.Open(config.Store.DatabaseURL)
	if err != nil {
		log.Fatal(err)
		return
	}
	//repo
	userRepo := userRepo.NewRepository(db)
	//service
	userSrv := userSrv.NewService(userRepo)
	//handler
	userHandler := userHandler.NewHandler(userSrv)
	s := apiserver.New(config)
	logger := s.GetLogger()
	logger.Info("Starting API server")

	s.ConfigureRouter(userHandler)

	if err := s.Run(); err != nil {
		panic(err)
	}
}
