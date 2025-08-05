package main

import (
	"github.com/iamdmitryvolkov0/microservices/gateway-service/internal/routes"
	"github.com/iamdmitryvolkov0/microservices/gateway-service/internal/services"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"net/http"
	"os"
)

const (
	port = ":8080" //todo: env file
)

func main() {
	logger := initLogger()

	grpcConn, err := grpc.NewClient("db:8081", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to connect to DB service")
	}
	defer grpcConn.Close()

	s := services.NewGatewayService(logger, grpcConn)
	startServer(s, logger)
}

func startServer(s *services.GatewayService, logger zerolog.Logger) {
	logger.Info().Msg("Starting Gateway service on :8080")
	if err := http.ListenAndServe(port, routes.InitRoutes(s)); err != nil {
		logger.Fatal().Err(err).Msg("Failed to start server")
	}
}

func initLogger() zerolog.Logger {
	logFile, err := os.OpenFile("/logs/gateway.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}
	defer logFile.Close() //todo: make logs great again
	logger := zerolog.New(logFile).With().Timestamp().Logger()

	return logger
}
