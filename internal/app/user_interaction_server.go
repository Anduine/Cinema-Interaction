package app

import (
	"interaction-service/internal/config"
	"interaction-service/internal/delivery/rest"
	"interaction-service/internal/repository"
	"interaction-service/internal/server"
	"interaction-service/internal/service"
	"interaction-service/internal/storage"
	"interaction-service/pkg/database"
	"interaction-service/pkg/jwt"
	"interaction-service/pkg/s3db"
)

func Run(cfg *config.Config) {
	db := database.NewPostgresConnection(&cfg.DB)
	defer db.Close()

	minioClient := s3db.NewMinioClient(&cfg.S3)

	fileStorage := storage.NewMinioStorage(minioClient, cfg.S3.PublicBucket)

	// rabbitmqClient := rabbitmq.NewRabbitMQClient(&cfg.RabbitMQ)
	// defer rabbitmqClient.Close()

	jwtManager := jwt.NewManager(cfg.Tokens.SecretJWTKey)

	repo := repository.NewPostgresInteractionRepo(db)
	interactionService := service.NewInteractionService(repo, fileStorage, cfg.S3.PublicBucket)
	handler := rest.NewInteractionHandler(interactionService)

	router := server.NewRouter(handler, jwtManager, cfg.InternalAPIKey)

	server.StartServer(cfg.Port, cfg.Timeout, router)
}
