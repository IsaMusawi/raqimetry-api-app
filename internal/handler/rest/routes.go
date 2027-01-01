package rest

import (
	"raqimetry-app/internal/config"
	"raqimetry-app/internal/engine"
	"raqimetry-app/internal/grpcclient"
	"raqimetry-app/internal/handler/controller"
	"raqimetry-app/internal/middleware"
	"raqimetry-app/model/constant"
	"time"

	"go.uber.org/fx"
)

func RegisterRoutes(
	r *engine.RequestHandler,
	authCtrl *controller.AuthController,
	appCtrl *controller.AppController,
	blogCtrl *controller.BlogController,
	portofolioCtrl *controller.PortofolioController,
	mediaCtrl *controller.MediaController,
	clients *grpcclient.Clients,
	cfg *config.Config,
) {
	v1 := r.Group("/" + constant.APP_NAME + "/v1")
	authGuard := middleware.AuthRequired(clients, cfg)
	authRateLimit := middleware.RateLimitByIP(cfg.AuthRateLimitRPM, time.Minute)
	payloadCrypto := middleware.PayloadCrypto(cfg)

	// Auth Proxy (Web -> api/app -> gRPC api/auth)
	auth := v1.Group("/auth")
	{
		auth.POST("/login", authRateLimit, authCtrl.Login)
		auth.POST("/refresh", authRateLimit, authCtrl.Refresh)
		auth.POST("/logout", authCtrl.Logout)
		auth.GET("/me", authGuard, authCtrl.Me)
	}

	// Public Content & Media
	v1.GET("/profile", appCtrl.GetProfile)
	v1.GET("/categories", appCtrl.ListCategories)
	v1.GET("/tags", appCtrl.ListTags)
	v1.GET("/posts", blogCtrl.ListPublicPosts)
	v1.GET("/posts/:slug", blogCtrl.GetPostBySlug)
	v1.GET("/portfolios", portofolioCtrl.ListPublicPortfolios)
	v1.GET("/portfolios/:id", portofolioCtrl.GetPortfolioByID)
	v1.GET("/media/:id", mediaCtrl.StreamMedia)

	// Admin Protected Endpoints
	admin := v1.Group("/admin", authGuard, payloadCrypto)
	{
		admin.GET("/categories", appCtrl.ListAllCategories)
		admin.POST("/categories", appCtrl.CreateCategory)
		admin.PUT("/categories/:id", appCtrl.UpdateCategory)
		admin.DELETE("/categories/:id", appCtrl.DeleteCategory)

		admin.GET("/tags", appCtrl.ListAllTags)
		admin.POST("/tags", appCtrl.CreateTag)
		admin.PUT("/tags/:id", appCtrl.UpdateTag)
		admin.DELETE("/tags/:id", appCtrl.DeleteTag)

		admin.GET("/posts", blogCtrl.ListAllPosts)
		admin.GET("/posts/:id", blogCtrl.GetPostByID)
		admin.POST("/posts", blogCtrl.CreatePost)
		admin.PUT("/posts/:id", blogCtrl.UpdatePost)
		admin.DELETE("/posts/:id", blogCtrl.DeletePost)

		admin.GET("/portfolios", portofolioCtrl.ListAllPortfolios)
		admin.POST("/portfolios", portofolioCtrl.CreatePortfolio)
		admin.PUT("/portfolios/:id", portofolioCtrl.UpdatePortfolio)
		admin.DELETE("/portfolios/:id", portofolioCtrl.DeletePortfolio)

		admin.POST("/media/upload", mediaCtrl.UploadMedia)
		admin.DELETE("/media/:id", mediaCtrl.DeleteMedia)

		admin.PUT("/profile", appCtrl.UpdateProfile)
		admin.PUT("/password", authCtrl.ChangePassword)
	}
}

var Module = fx.Module(
	"rest_handler",
	fx.Invoke(RegisterRoutes),
)