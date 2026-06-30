package routes

// EXAMPLE: How to integrate UserController with routes
// This file shows how to extend the project with the new user controller pattern

// Example of how to set up routes with the new layers
// Uncomment and integrate when ready to use the full pattern

/*
func SetupUserRoutes(router *gin.Engine) {
	// Initialize repository layer
	userRepo := repositories.NewUserRepository()

	// Initialize service layer
	userService := services.NewUserService()

	// Initialize controller with injected dependencies
	userController := controllers.NewUserController(userService, userRepo)

	// Setup routes with the controller
	protected := router.Group("/api/v1")
	protected.Use(middleware.AuthMiddleware())
	{
		// User endpoints using the new pattern
		protected.GET("/profile", userController.GetUserProfile)
		protected.GET("/users", userController.GetAllUsers)
		protected.PUT("/profile", userController.UpdateProfile)
		protected.POST("/users", userController.CreateUser)
		protected.DELETE("/users/:id", userController.DeleteUser)
	}
}
*/

// INTEGRATION GUIDE:
//
// 1. Create repository (data access layer):
//    repo := repositories.NewUserRepository()
//
// 2. Create service (business logic layer):
//    service := services.NewUserService()
//
// 3. Inject into controller (HTTP layer):
//    controller := controllers.NewUserController(service, repo)
//
// 4. Register routes:
//    protected.GET("/profile", controller.GetUserProfile)
//
// PATTERN FLOW:
// HTTP Request -> Controller -> Service -> Repository -> Database
//
// BENEFITS:
// - Easy to test (mock each layer)
// - Easy to extend (add caching, validation, etc.)
// - Clear separation of concerns
// - Reusable services in multiple controllers
