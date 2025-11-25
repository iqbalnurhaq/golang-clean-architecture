package main

import (
	"clean-architecture/internal/config"
	"fmt"

	"github.com/gofiber/fiber/v3"
)

func main() {
	viperConfig := config.NewViper()
	log := config.NewLogger(viperConfig)
	db := config.NewDatabase(viperConfig, log)
	validate := config.NewValidator(viperConfig)
	app := config.NewFiber(viperConfig)

	config.Bootstrap(&config.BootstrapConfig{
		DB:       db,
		App:      app,
		Log:      log,
		Validate: validate,
		Config:   viperConfig,
	})

	webPort := viperConfig.GetInt("web.port")
	err := app.Listen(fmt.Sprintf(":%d", webPort), fiber.ListenConfig{
		EnablePrefork: true,
	})

	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

}
