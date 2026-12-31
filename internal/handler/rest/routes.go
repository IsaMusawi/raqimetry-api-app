package rest

import (
	"raqimetry-app/internal/config"
	"raqimetry-app/internal/engine"
	"raqimetry-app/internal/grpcclient"
	"raqimetry-app/internal/handler/controller"
	"raqimetry-app/internal/middleware"
	"raqimetry-app/model/constant"

	"go.uber.org/fx"
)

func RegisterRoutes(
	r *engine.RequestHandler,
	authCtrl *controller.AuthController,
	appCtrl *controller.AppController,
	mediaCtrl *controller.MediaController,
	clients *grpcclient.Clients,
	cfg *config.Config,
) {
	v1 := r.Group("/" + constant.APP_NAME + "/v1")
	authGuard := middleware.AuthRequired(clients, cfg)

	// Auth Proxy (Web -> api/app -> gRPC api/auth)
	auth := v1.Group("/auth")
	{
		auth.POST("/login", authCtrl.Login)
		auth.POST("/refresh", authCtrl.Refresh)
		auth.POST("/logout", authCtrl.Logout)
		auth.GET("/me", authGuard, authCtrl.Me)
	}

	// Public Content & Media
	v1.GET("/profile", appCtrl.GetProfile)
	v1.GET("/categories", appCtrl.ListCategories)
	v1.GET("/tags", appCtrl.ListTags)
	v1.GET("/posts", appCtrl.ListPublicPosts)
	v1.GET("/posts/:slug", appCtrl.GetPostBySlug)
	v1.GET("/portfolios", appCtrl.ListPublicPortfolios)
	v1.GET("/portfolios/:id", appCtrl.GetPortfolioByID)
	v1.GET("/media/:id", mediaCtrl.StreamMedia)

	// Admin Protected Endpoints
	admin := v1.Group("/admin", authGuard)
	{
		admin.GET("/categories", appCtrl.ListAllCategories)
		admin.POST("/categories", appCtrl.CreateCategory)
		admin.PUT("/categories/:id", appCtrl.UpdateCategory)
		admin.DELETE("/categories/:id", appCtrl.DeleteCategory)

		admin.GET("/tags", appCtrl.ListAllTags)
		admin.POST("/tags", appCtrl.CreateTag)
		admin.PUT("/tags/:id", appCtrl.UpdateTag)
		admin.DELETE("/tags/:id", appCtrl.DeleteTag)

		admin.GET("/posts", appCtrl.ListAllPosts)
		admin.GET("/posts/:id", appCtrl.GetPostByID)
		admin.POST("/posts", appCtrl.CreatePost)
		admin.PUT("/posts/:id", appCtrl.UpdatePost)
		admin.DELETE("/posts/:id", appCtrl.DeletePost)

		admin.GET("/portfolios", appCtrl.ListAllPortfolios)
		admin.POST("/portfolios", appCtrl.CreatePortfolio)
		admin.PUT("/portfolios/:id", appCtrl.UpdatePortfolio)
		admin.DELETE("/portfolios/:id", appCtrl.DeletePortfolio)

		admin.POST("/media/upload", mediaCtrl.UploadMedia)
		admin.DELETE("/media/:id", mediaCtrl.DeleteMedia)

		admin.PUT("/profile", appCtrl.UpdateProfile)
		admin.PUT("/password", authCtrl.ChangePassword)
	}
}

var Module = fx.Module(
	"rest_handler",
	fx.Provide(
		controller.NewAuthController,
		controller.NewAppController,
		controller.NewMediaController,
	),
	fx.Invoke(RegisterRoutes),
)