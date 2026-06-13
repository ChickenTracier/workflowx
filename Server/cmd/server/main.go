package main

import (
	"log"

	"wf-server/internal/config"
	"wf-server/internal/model"
	"wf-server/internal/router"
)

// @title           WF Server - ComfyUI Workflow Sharing
// @version         1.0
// @description     A ComfyUI workflow sharing platform with Civitai integration.
// @host            localhost:8080
// @BasePath        /api/v1
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := model.InitDB(cfg.DB)
	if err != nil {
		log.Fatalf("failed to init database: %v", err)
	}

	if err := model.AutoMigrate(db); err != nil {
		log.Fatalf("failed to auto migrate: %v", err)
	}

	r := router.Setup(cfg, db)

	log.Printf("server starting on %s", cfg.Server.Addr())

	// docs.SwaggerInfo.BasePath = "/api/v1"
	if err := r.Run(cfg.Server.Addr()); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
