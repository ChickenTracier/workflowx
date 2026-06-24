package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"

	"wf-server/internal/config"
	"wf-server/internal/model"
	"wf-server/internal/router"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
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

	pidFile := filepath.Join(filepath.Dir(os.Args[0]), "server.pid")
	if err := acquirePIDLock(pidFile); err != nil {
		log.Fatalf("%v", err)
	}
	defer os.Remove(pidFile)

	setupSwaggerHost(cfg)

	db, err := model.InitDB(cfg.DB)
	if err != nil {
		log.Fatalf("failed to init database: %v", err)
	}

	if err := model.AutoMigrate(db); err != nil {
		log.Fatalf("failed to auto migrate: %v", err)
	}

	cacheDB, err := initCacheDB()
	if err != nil {
		log.Printf("warning: failed to init cache db: %v (cache disabled)", err)
	}

	r := router.Setup(cfg, db, cacheDB, configPath)

	log.Printf("server starting on %s", cfg.Server.Addr())
	if err := r.Run(cfg.Server.Addr()); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}

func initCacheDB() (*gorm.DB, error) {
	cachePath := filepath.Join(filepath.Dir(os.Args[0]), "civitai_cache.db")
	if _, err := os.Stat(cachePath); os.IsNotExist(err) {
		cachePath = "civitai_cache.db"
	}
	db, err := gorm.Open(sqlite.Open(cachePath), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&model.CivitaiCache{}, &model.CivitaiLocalIndex{}); err != nil {
		return nil, err
	}
	log.Printf("cache db: %s", cachePath)
	return db, nil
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

func acquirePIDLock(path string) error {
	pid := os.Getpid()
	if existing, err := os.ReadFile(path); err == nil {
		oldPID, _ := strconv.Atoi(string(existing))
		if oldPID > 0 && processExists(oldPID) {
			return fmt.Errorf("server already running (pid %d)", oldPID)
		}
	}
	return os.WriteFile(path, []byte(strconv.Itoa(pid)), 0644)
}
