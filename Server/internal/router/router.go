package router

import (
	"log"
	"time"

	"wf-server/internal/config"
	"wf-server/internal/handler"
	"wf-server/internal/middleware"
	"wf-server/internal/repository"
	"wf-server/internal/service"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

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
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	userRepo := repository.NewUserRepo(db)
	workflowRepo := repository.NewWorkflowRepo(db)
	commentRepo := repository.NewCommentRepo(db)
	likeRepo := repository.NewLikeRepo(db)
	starRepo := repository.NewStarRepo(db)
	modelRefRepo := repository.NewModelRefRepo(db)
	verifyRepo := repository.NewVerifyRepo(db)
	civitaiFavoriteRepo := repository.NewCivitaiFavoriteRepo(db)

	emailService := service.NewEmailService(cfg.SMTP)
	verifyService := service.NewVerifyService(verifyRepo, userRepo, emailService)

	authService := service.NewAuthService(userRepo, cfg.JWT, verifyService)
	var cacheSvc *service.CacheService
	if cfg.Civitai.EnableCache && cacheDB != nil {
		cacheSvc = service.NewCacheService(cacheDB, cfg.Civitai.CacheTTL)
		cacheSvc.StartCleanupJob(1 * time.Hour)
	}
	civitaiService := service.NewCivitaiService(cfg.Civitai, cacheSvc)

	authHandler := handler.NewAuthHandler(authService, userRepo)
	civitaiHandler := handler.NewCivitaiHandler(civitaiService, authService, civitaiFavoriteRepo)
	uploadHandler := handler.NewUploadHandler(cfg.Upload)
	verifyHandler := handler.NewVerifyHandler(verifyService)

	workflowService := service.NewWorkflowService(workflowRepo, modelRefRepo, likeRepo, starRepo, commentRepo, civitaiService)
	workflowHandler := handler.NewWorkflowHandler(workflowService)

	commentHandler := handler.NewCommentHandler(commentRepo, workflowRepo)

	imageHandler := handler.NewImageHandler(cfg.Civitai.ImageCacheDir, cfg.Civitai.ProxyURL, cfg.Civitai.EnableImageCache, cfg.Civitai.EnableProxy)

	userHandler := handler.NewUserHandler(userRepo, workflowRepo, starRepo, civitaiFavoriteRepo, authService, cacheSvc, cfg.Upload.AvatarDir)

	if configPath != "" {
		watcher := config.NewWatcher(configPath)
		watcher.OnReload(func(newCfg *config.Config) {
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
			auth.GET("/me", middleware.Auth(authService), authHandler.Me)
			auth.PATCH("/settings", middleware.Auth(authService), authHandler.UpdateSettings)
			auth.POST("/profile", middleware.Auth(authService), userHandler.UpdateProfile)
			auth.POST("/verify-email", verifyHandler.VerifyEmail)
			auth.POST("/verify-code", verifyHandler.VerifyByCode)
			auth.POST("/resend-code", verifyHandler.ResendCode)
		}

		models := api.Group("/models")
		{
			models.GET("/search", civitaiHandler.SearchModels)
			models.GET("/download/:id", civitaiHandler.DownloadModel)
			models.GET("/download-url", civitaiHandler.DownloadByURL)
			models.GET("/versions/:id", civitaiHandler.GetModelVersion)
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

		authed := api.Group("")
		authed.Use(middleware.Auth(authService))
		{
			authed.POST("/upload", uploadHandler.Upload)

			authed.POST("/workflows", workflowHandler.Create)
			authed.PUT("/workflows/:id", workflowHandler.Update)
			authed.DELETE("/workflows/:id", workflowHandler.Delete)

			authed.POST("/workflows/:id/like", workflowHandler.Like)
			authed.DELETE("/workflows/:id/like", workflowHandler.Unlike)
			authed.POST("/workflows/:id/star", workflowHandler.Star)
			authed.DELETE("/workflows/:id/star", workflowHandler.Unstar)

			authed.GET("/workflows/:id/comments", commentHandler.List)
			authed.POST("/workflows/:id/comments", commentHandler.Create)
			authed.DELETE("/workflows/:id/comments/:cid", commentHandler.Delete)
		}
	}

	return r
}
