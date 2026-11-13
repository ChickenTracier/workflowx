package router

import (
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"wf-server/internal/config"
	"wf-server/internal/handler"
	"wf-server/internal/middleware"
	"wf-server/internal/repository"
	"wf-server/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func previewBackendRequested(c *gin.Context) bool {
	if c.Request.Header.Get("X-Preview-Backend") != "" {
		return true
	}
	if c.Query("__backend") == "" {
		return false
	}
	path := c.Request.URL.Path
	return path == "/preview/ws" || strings.HasPrefix(path, "/preview/api/") || strings.HasPrefix(path, "/preview/internal/")
}

func Setup(cfg *config.Config, db *gorm.DB, cacheDB *gorm.DB, configPath string) *gin.Engine {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())

	r.Static("/uploads", cfg.Upload.Dir)
	if cfg.Upload.AvatarDir != "" {
		r.Static("/avatars", cfg.Upload.AvatarDir)
	}
	addSwaggerRoutes(r)

	userRepo := repository.NewUserRepo(db)
	workflowRepo := repository.NewWorkflowRepo(db)
	commentRepo := repository.NewCommentRepo(db)
	likeRepo := repository.NewLikeRepo(db)
	starRepo := repository.NewStarRepo(db)
	modelRefRepo := repository.NewModelRefRepo(db)
	verifyRepo := repository.NewVerifyRepo(db)
	civitaiFavoriteRepo := repository.NewCivitaiFavoriteRepo(db)
	modelBlockRepo := repository.NewModelBlockRepo(db)
	modelSummaryRepo := repository.NewModelSummaryRepo(db)
	modelCatalogRepo := repository.NewModelCatalogRepo(db)
	modelEmbeddingRepo := repository.NewModelEmbeddingRepo(db)
	conversationRepo := repository.NewConversationRepo(db)

	emailService := service.NewEmailService(cfg.SMTP)
	verifyService := service.NewVerifyService(verifyRepo, userRepo, emailService)

	altchaService := service.NewAltchaService(cfg.Altcha)

	authService := service.NewAuthService(userRepo, cfg.JWT, verifyService)
	var cacheSvc *service.CacheService
	if cfg.Civitai.EnableCache && cacheDB != nil {
		cacheSvc = service.NewCacheService(cacheDB, cfg.Civitai.CacheTTL)
		cacheSvc.StartCleanupJob(1 * time.Hour)
	}
	civitaiService := service.NewCivitaiService(cfg.Civitai, cacheSvc)

	authHandler := handler.NewAuthHandler(authService, userRepo, altchaService)
	civitaiHandler := handler.NewCivitaiHandler(civitaiService, authService, civitaiFavoriteRepo, modelBlockRepo)
	uploadHandler := handler.NewUploadHandler(cfg.Upload)
	verifyHandler := handler.NewVerifyHandler(verifyService)

	workflowService := service.NewWorkflowService(workflowRepo, modelRefRepo, likeRepo, starRepo, commentRepo, civitaiService)
	workflowHandler := handler.NewWorkflowHandler(workflowService)

	commentHandler := handler.NewCommentHandler(commentRepo, workflowRepo)

	imageHandler := handler.NewImageHandler(cfg.Civitai.ImageCacheDir, cfg.Civitai.ProxyURL, cfg.Civitai.EnableImageCache, cfg.Civitai.EnableProxy)

	userHandler := handler.NewUserHandler(userRepo, workflowRepo, starRepo, civitaiFavoriteRepo, authService, cacheSvc, cfg.Upload.AvatarDir)

	llmSvc := service.NewLLMService(cfg.LLM, filepath.Dir(configPath))
	embeddingSvc := service.NewEmbeddingService(cfg.ComfyGPT)
	modelCatalogSvc := service.NewModelCatalogService(modelCatalogRepo, modelSummaryRepo, modelEmbeddingRepo, embeddingSvc, civitaiService, llmSvc)
	adminHandler := handler.NewAdminHandler(userRepo, workflowRepo, modelBlockRepo, modelSummaryRepo, civitaiService, llmSvc)
	comfyGPTService := service.NewComfyGPTService(repository.NewComfyGPTRepo(db), llmSvc, embeddingSvc, modelCatalogSvc, conversationRepo)
	comfyGPTHandler := handler.NewComfyGPTHandler(comfyGPTService, conversationRepo)
	publicSummaryHandler := handler.NewPublicSummaryHandler(modelSummaryRepo)

	if configPath != "" {
		watcher := config.NewWatcher(configPath, cfg)
		watcher.OnReload(func(oldCfg, newCfg *config.Config) {
			if oldCfg != nil && (oldCfg.Server.Host != newCfg.Server.Host ||
				oldCfg.Server.Port != newCfg.Server.Port ||
				oldCfg.Server.Mode != newCfg.Server.Mode) {
				pidFile := filepath.Join(filepath.Dir(os.Args[0]), "server.pid")
				os.Remove(pidFile)
				if newCfg.Server.AutoRestart {
					log.Printf("[config] server config changed — self-restarting")
					exe, _ := os.Executable()
					cmd := exec.Command(exe, os.Args[1:]...)
					cmd.Stdout = os.Stdout
					cmd.Stderr = os.Stderr
					cmd.Env = os.Environ()
					if err := cmd.Start(); err != nil {
						log.Printf("[config] restart failed: %v", err)
					}
				} else {
					log.Printf("[config] server config changed — shutting down (manual restart required)")
				}
				os.Exit(0)
			}
			civitaiService.ReloadConfig(newCfg)
			imageHandler.ReloadProxyURL(newCfg.Civitai.ProxyURL, newCfg.Civitai.EnableProxy)
		})
		if err := watcher.Start(); err != nil {
			log.Printf("[config] watcher start failed: %v", err)
		}
	}

	api := r.Group("/api/v1")
	{
		api.GET("/ping", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "pong"})
		})

		api.GET("/images/civitai", imageHandler.ProxyCivitai)

		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.GET("/turnstile-config", authHandler.TurnstileConfig)
			auth.GET("/altcha-status", authHandler.AltchaStatus)
			auth.GET("/altcha-challenge", authHandler.AltchaChallenge)
			auth.GET("/me", middleware.Auth(authService), authHandler.Me)
			auth.PATCH("/settings", middleware.Auth(authService), authHandler.UpdateSettings)
			auth.POST("/profile", middleware.Auth(authService), userHandler.UpdateProfile)
			auth.PATCH("/password", middleware.Auth(authService), authHandler.ChangePassword)
			auth.POST("/verify-email", verifyHandler.VerifyEmail)
			auth.POST("/verify-code", verifyHandler.VerifyByCode)
			auth.POST("/resend-code", verifyHandler.ResendCode)
		}

		models := api.Group("/models")
		{
			models.GET("/search", civitaiHandler.SearchModels)
			models.GET("/download/:id", civitaiHandler.DownloadModel)
			models.GET("/versions/:id", civitaiHandler.GetModelVersion)
			models.GET("/:id/summary", publicSummaryHandler.GetModelSummary)
			models.GET("/:id", civitaiHandler.GetModel)
		}

		modelStar := api.Group("/models")
		modelStar.Use(middleware.Auth(authService))
		{
			modelStar.POST("/:id/star", civitaiHandler.StarModel)
			modelStar.DELETE("/:id/star", civitaiHandler.UnstarModel)
			modelStar.GET("/:id/starred", civitaiHandler.IsModelStarred)
		}

		api.GET("/workflows", workflowHandler.List)
		api.GET("/workflows/:id", middleware.OptionalAuth(authService), workflowHandler.GetByID)

		api.GET("/users/:id", userHandler.GetProfile)
		api.GET("/users/:id/workflows", userHandler.GetUserWorkflows)
		api.GET("/users/:id/favorites", userHandler.GetUserFavorites)

		api.GET("/workflows/:id/comments", commentHandler.List)

		authed := api.Group("")
		authed.Use(middleware.Auth(authService))
		{
			authed.POST("/upload", uploadHandler.Upload)
			authed.POST("/models/download-manifest", civitaiHandler.DownloadManifest)
			authed.POST("/comfygpt/chat", comfyGPTHandler.Chat)
			authed.GET("/comfygpt/conversations", comfyGPTHandler.ListConversations)
			authed.GET("/comfygpt/conversations/:id", comfyGPTHandler.GetConversation)
			authed.PATCH("/comfygpt/conversations/:id", comfyGPTHandler.RenameConversation)
			authed.DELETE("/comfygpt/conversations/:id", comfyGPTHandler.DeleteConversation)

			authed.POST("/workflows", workflowHandler.Create)
			authed.PUT("/workflows/:id", workflowHandler.Update)
			authed.DELETE("/workflows/:id", workflowHandler.Delete)

			authed.POST("/workflows/:id/like", workflowHandler.Like)
			authed.DELETE("/workflows/:id/like", workflowHandler.Unlike)
			authed.POST("/workflows/:id/star", workflowHandler.Star)
			authed.DELETE("/workflows/:id/star", workflowHandler.Unstar)

			authed.POST("/workflows/:id/comments", commentHandler.Create)
			authed.DELETE("/workflows/:id/comments/:cid", commentHandler.Delete)
		}

		admin := api.Group("/admin")
		admin.Use(middleware.Auth(authService), middleware.AdminOnly(userRepo))
		{
			admin.GET("/users", adminHandler.ListUsers)
			admin.GET("/users/:id", adminHandler.GetUser)
			admin.DELETE("/users/:id", adminHandler.DeleteUser)
			admin.PATCH("/users/:id/ban", adminHandler.BanUser)
			admin.PATCH("/users/:id/username", adminHandler.UpdateUsername)
			admin.PATCH("/users/:id/password", adminHandler.ResetPassword)

			admin.GET("/workflows", adminHandler.ListWorkflows)
			admin.DELETE("/workflows/:id", adminHandler.DeleteWorkflow)
			admin.PATCH("/workflows/:id/hide", adminHandler.HideWorkflow)

			admin.GET("/models/blocked", adminHandler.ListBlockedModels)
			admin.POST("/models/:id/block", adminHandler.BlockModel)
			admin.DELETE("/models/:id/block", adminHandler.UnblockModel)
			admin.GET("/models/:id/summary", adminHandler.GetModelSummary)
			admin.POST("/models/:id/summarize", adminHandler.SummarizeModel)
			admin.GET("/models/summaries", adminHandler.ListModelSummaries)
			admin.PATCH("/models/summaries/:id/hide", adminHandler.HideModelSummary)
			admin.DELETE("/models/summaries/:id", adminHandler.DeleteModelSummary)

			admin.GET("/comfygpt/settings", comfyGPTHandler.GetSettings)
			admin.PUT("/comfygpt/settings", comfyGPTHandler.SaveSettings)
			admin.GET("/comfygpt/status", comfyGPTHandler.Status)
			admin.POST("/comfygpt/test", comfyGPTHandler.Test)
		}
	}

	exe, _ := os.Executable()
	absPreviewDir := filepath.Join(filepath.Dir(exe), "preview")
	handler.InitPreviewHandler(filepath.Join(absPreviewDir, "object_info.json"))
	r.StaticFile("/object_info", filepath.Join(absPreviewDir, "object_info.json"))
	r.GET("/api/object_info", handler.GetObjectInfo)
	log.Printf("[preview] serving static from: %s", absPreviewDir)

	previewFileServer := http.FileServer(http.Dir(filepath.Join(absPreviewDir, "static")))
	minimalFileServer := http.FileServer(http.Dir(filepath.Join(absPreviewDir, "minimal")))

	r.GET("/preview", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/preview/")
	})
	r.Any("/preview/*filepath", func(c *gin.Context) {
		if previewBackendRequested(c) {
			handler.ProxyToBackend(c)
			return
		}
		file := c.Param("filepath")
		if (file == "/" || file == "/index.html") && handler.EmbeddedIndex(c, filepath.Join(absPreviewDir, "static")) {
			return
		}
		if strings.HasPrefix(file, "/remote/") {
			handler.PlaygroundResource(c, file)
			return
		}

		if strings.HasPrefix(file, "/minimal") {
			if file == "/minimal" {
				c.Redirect(http.StatusMovedPermanently, "/preview/minimal/")
				return
			}
			minimalFile := strings.TrimPrefix(file, "/minimal")
			if minimalFile == "" || minimalFile == "/" {
				minimalFile = "/"
			}
			switch {
			case minimalFile == "/user.css" || minimalFile == "/user.css/":
				c.String(200, "/* empty */")
			default:
				c.Request.URL.Path = minimalFile
				minimalFileServer.ServeHTTP(c.Writer, c.Request)
			}
			return
		}

		switch {
		case file == "/api/object_info":
			handler.GetObjectInfo(c)
		case strings.HasPrefix(file, "/api/userdata"):
			c.JSON(200, []string{})
		case file == "/user.css" || file == "/user.css/":
			c.String(200, "/* empty */")
		default:
			c.Request.URL.Path = file
			previewFileServer.ServeHTTP(c.Writer, c.Request)
		}
	})

	api.GET("/preview/workflow", handler.PreviewWorkflow)

	r.GET("/system_stats", func(c *gin.Context) {
		c.JSON(200, gin.H{"system": gin.H{"argv": []any{}}})
	})
	r.GET("/api/experiments", func(c *gin.Context) {
		c.JSON(200, gin.H{})
	})
	r.GET("/api/queue", func(c *gin.Context) {
		c.JSON(200, gin.H{"queue_running": []any{}, "queue_pending": []any{}})
	})
	r.GET("/api/history", func(c *gin.Context) {
		c.JSON(200, gin.H{})
	})

	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/api/") || strings.HasPrefix(path, "/internal/") || path == "/ws" {
			c.JSON(http.StatusNotFound, gin.H{"code": 40400, "message": "not found"})
			return
		}
		if cfg.Security.RedirectEnabled && cfg.Security.RedirectURL != "" {
			url := cfg.Security.RedirectURL
			if !strings.Contains(url, "://") {
				url = "https://" + url
			}
			c.Redirect(http.StatusMovedPermanently, url)
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"code": 40400, "message": "not found"})
	})

	return r
}
