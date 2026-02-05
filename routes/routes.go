package routes

import (
	"apispider-backend/controllers"
	"apispider-backend/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.Use(middleware.CORSMiddleware())
	
	// Mock subdomain middleware - handles requests like {slug}.mocks.lvh.me
	r.Use(middleware.MockSubdomainMiddleware())

	// Doc subdomain middleware - handles requests like doc-{slug}.apispider.com
	r.Use(middleware.DocSubdomainMiddleware())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Public routes
	auth := r.Group("/api/v1/auth")
	{
		auth.POST("/signup", controllers.Signup)
		auth.POST("/login", controllers.Login)
		auth.POST("/confirm/:token", controllers.ConfirmEmail)
		auth.POST("/resend-confirmation", controllers.ResendConfirmation)
		auth.POST("/forgot-password", controllers.ForgotPassword)
		auth.POST("/reset-password", controllers.ResetPassword)
	}

	invitationsPublic := r.Group("/api/v1/invitations")
	{
		invitationsPublic.GET("/:token", controllers.GetWorkspaceInvitation)
	}

	// Public test routes
	test := r.Group("/api/v1/test")
	{
		test.GET("/cookies", controllers.TestCookies)
	}

	// Debug routes
	debug := r.Group("/api/v1/debug")
	{
		debug.GET("/bearer", controllers.DebugBearerAuth)
		debug.GET("/basic", controllers.DebugBasicAuth)
		debug.GET("/apikey", controllers.DebugApiKeyAuth)
		debug.GET("/apikey-query", controllers.DebugApiKeyQueryAuth)
		debug.GET("/oauth2-bearer", controllers.DebugOAuthBearerAuth)
		debug.GET("/oauth2-mac", controllers.DebugOAuthMacAuth)
		debug.GET("/hawk", controllers.DebugHawkAuth)
		debug.GET("/aws", controllers.DebugAwsAuth)
		debug.GET("/params", controllers.DebugParams)
		debug.GET("/headers", controllers.DebugHeaders)
		debug.POST("/form-data", controllers.DebugFormData)
		debug.POST("/body", controllers.DebugBody)
	}

	// Protected routes
	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware())
	{
		// User
		api.GET("/me", controllers.GetMe)
		api.PUT("/user/name", controllers.UpdateName)
		api.PUT("/user/password", controllers.UpdatePassword)
		api.PUT("/user/theme", controllers.UpdateTheme)
		api.PUT("/user/avatar", controllers.UpdateAvatar)
		api.DELETE("/user/avatar", controllers.RemoveAvatar)

		// Collections
		collections := api.Group("/collections")
		{
			collections.GET("", controllers.GetCollections)
			collections.GET("/:id", controllers.GetCollection)
			collections.POST("", controllers.CreateCollection)
			collections.PUT("/:id", controllers.UpdateCollection)
			collections.DELETE("/:id", controllers.DeleteCollection)
		}

		// Requests
		requests := api.Group("/requests")
		{
			requests.GET("", controllers.GetRequests)
			requests.GET("/:id", controllers.GetRequest)
			requests.POST("", controllers.CreateRequest)
			requests.PUT("/:id", controllers.UpdateRequest)
			requests.DELETE("/:id", controllers.DeleteRequest)
			requests.POST("/execute", controllers.ExecuteRequest)
		}

		// History
		history := api.Group("/history")
		{
			history.GET("", controllers.GetHistory)
			history.GET("/:id", controllers.GetHistoryByID)
			history.POST("", controllers.CreateHistory)
			history.DELETE("/:id", controllers.DeleteHistory)
			history.DELETE("", controllers.ClearHistory)
		}

		// Environments
		environments := api.Group("/environments")
		{
			environments.GET("", controllers.GetEnvironments)
			environments.GET("/:id", controllers.GetEnvironment)
			environments.POST("", controllers.CreateEnvironment)
			environments.PUT("/:id", controllers.UpdateEnvironment)
			environments.DELETE("/:id", controllers.DeleteEnvironment)
			environments.POST("/:id/activate", controllers.SetActiveEnvironment)
		}

		// Global Variables
		api.GET("/global-variables", controllers.GetGlobalVariables)
		api.PUT("/global-variables", controllers.UpdateGlobalVariables)

		// Workspaces
		workspaces := api.Group("/workspaces")
		{
			workspaces.GET("", controllers.GetWorkspaces)
			workspaces.GET("/:id", controllers.GetWorkspace)
			workspaces.GET("/:id/members", controllers.GetWorkspaceMembers)
			workspaces.DELETE("/:id/members/:memberId", controllers.RemoveWorkspaceMember)
			workspaces.GET("/:id/invitations", controllers.GetWorkspaceInvitations)
			workspaces.POST("/:id/invitations/:invitationId/resend", controllers.ResendWorkspaceInvitation)
			workspaces.POST("/:id/invitations/:invitationId/revoke", controllers.RevokeWorkspaceInvitation)
			workspaces.POST("", controllers.CreateWorkspace)
			workspaces.PUT("/:id", controllers.UpdateWorkspace)
			workspaces.DELETE("/:id", controllers.DeleteWorkspace)
			workspaces.POST("/:id/invitations", controllers.CreateWorkspaceInvitation)
		}

		// Invitations
		invitations := api.Group("/invitations")
		{
			invitations.POST("/:token/accept", controllers.AcceptWorkspaceInvitation)
		}

		// Mocks
		mocks := api.Group("/mocks")
		{
			mocks.GET("", controllers.GetMocks)
			mocks.GET("/config", controllers.GetMockConfig)
			mocks.GET("/:id", controllers.GetMock)
			mocks.POST("", controllers.CreateMock)
			mocks.PUT("/:id", controllers.UpdateMock)
			mocks.DELETE("/:id", controllers.DeleteMock)
		}

		// API Docs
		apidocs := api.Group("/apidocs")
		{
			apidocs.GET("", controllers.GetAPIDocs)
			apidocs.GET("/config", controllers.GetAPIDocConfig)
			apidocs.GET("/:id", controllers.GetAPIDoc)
			apidocs.POST("", controllers.CreateAPIDoc)
			apidocs.PUT("/:id", controllers.UpdateAPIDoc)
			apidocs.DELETE("/:id", controllers.DeleteAPIDoc)
		}
	}

	// Public mock serving endpoint
	r.Any("/mock/:slug/*path", controllers.ServeMock)

	// Public API doc serving endpoints
	r.GET("/doc/:slug", controllers.ServeAPIDoc)
	r.GET("/doc/:slug/data", controllers.ServeAPIDocData)
}
