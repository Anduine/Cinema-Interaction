package main

import (
	"interaction-service/internal/app"
	"interaction-service/internal/config"
	"interaction-service/pkg/logger"
)

func main() {
	config := config.MustLoadConfig()

	logger.SetupGlobalLogger(config.Logger.Env, config.Logger.LogLevel, config.Logger.LogTimeZone)

	app.Run(config)
}
