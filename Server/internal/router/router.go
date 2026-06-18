package router

import (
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

func Setup(cfg *config.Config, db *gorm.DB, cacheDB *gorm.DB) *gin.Engine {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())

	r.Static("/uploads", cfg.Upload.Dir)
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
	civitaiService := service.NewCivitaiService(cfg.Civitai, func() *service.CacheService {
		if cacheDB != nil {
			return service.NewCacheService(cacheDB, cfg.Civitai.CacheTTL)
		}
		return nil
	}())

	authHandler := handler.NewAuthHandler(authService, userRepo)
	civitaiHandler := handler.NewCivitaiHandler(civitaiService, authService, civitaiFavoriteRepo)
	uploadHandler := handler.NewUploadHandler(cfg.Upload)
	verifyHandler := handler.NewVerifyHandler(verifyService)

	workflowService := service.NewWorkflowService(workflowRepo, modelRefRepo, likeRepo, starRepo, commentRepo, civitaiService)
	workflowHandler := handler.NewWorkflowHandler(workflowService)

	commentHandler := handler.NewCommentHandler(commentRepo, workflowRepo)

	imageHandler := handler.NewImageHandler(cfg.Civitai.ImageCacheDir, cfg.Civitai.ProxyURL)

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
		api.GET("/workflows/:id", workflowHandler.GetByID)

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
