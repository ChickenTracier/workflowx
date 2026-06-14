package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"wf-server/docs"
	"wf-server/internal/config"
	"wf-server/internal/model"
	"wf-server/internal/router"
)

// @title           WF Server - ComfyUI Workflow Sharing
// @version         1.0
// @description     A ComfyUI workflow sharing platform with Civitai integration.
// @BasePath        /api/v1
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "", "path to config file")
	flag.Parse()

	if configPath == "" {
		configPath = findConfig()
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	host := cfg.Server.Host
	if host == "" {
		host = "localhost"
	}
	docs.SwaggerInfo.Host = fmt.Sprintf("%s:%d", host, cfg.Server.Port)

	db, err := model.InitDB(cfg.DB)
	if err != nil {
		log.Fatalf("failed to init database: %v", err)
	}

	if err := model.AutoMigrate(db); err != nil {
		log.Fatalf("failed to auto migrate: %v", err)
	}

	r := router.Setup(cfg, db)

	log.Printf("server starting on %s", cfg.Server.Addr())
	if err := r.Run(cfg.Server.Addr()); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}

func findConfig() string {
	paths := []string{
		"config.yaml",
		"Server/config.yaml",
	}

	if exe, err := os.Executable(); err == nil {
		paths = append(paths, filepath.Join(filepath.Dir(exe), "config.yaml"))
	}

	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}

	return "config.yaml"
}
