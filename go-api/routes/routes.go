package routes

import (
	"gotest-api/config"
	"gotest-api/controllers"
	"gotest-api/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter(cfg *config.Config) *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	authController := controllers.NewAuthController(cfg)
	userController := controllers.NewUserController()
	roleController := controllers.NewRoleController()
	permissionController := controllers.NewPermissionController()

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authController.Register)
			auth.POST("/login", authController.Login)
			auth.GET("/me", middleware.AuthMiddleware(cfg), authController.Me)
		}

		users := api.Group("/users")
		users.Use(middleware.AuthMiddleware(cfg))
		{
			users.GET("", middleware.RoleMiddleware("admin"), userController.GetUsers)
			users.GET("/:id", middleware.RoleMiddleware("admin"), userController.GetUser)
			users.PUT("/:id", middleware.RoleMiddleware("admin"), userController.UpdateUser)
			users.DELETE("/:id", middleware.RoleMiddleware("admin"), userController.DeleteUser)
			users.POST("/:id/roles", middleware.RoleMiddleware("admin"), userController.AssignRole)
			users.DELETE("/:id/roles/:role", middleware.RoleMiddleware("admin"), userController.RemoveRole)
		}

		roles := api.Group("/roles")
		roles.Use(middleware.AuthMiddleware(cfg))
		{
			roles.GET("", middleware.RoleMiddleware("admin"), roleController.GetRoles)
			roles.GET("/:id", middleware.RoleMiddleware("admin"), roleController.GetRole)
			roles.POST("", middleware.RoleMiddleware("admin"), roleController.CreateRole)
			roles.PUT("/:id", middleware.RoleMiddleware("admin"), roleController.UpdateRole)
			roles.DELETE("/:id", middleware.RoleMiddleware("admin"), roleController.DeleteRole)
			roles.POST("/:id/permissions", middleware.RoleMiddleware("admin"), roleController.AssignPermission)
			roles.DELETE("/:id/permissions/:permission", middleware.RoleMiddleware("admin"), roleController.RemovePermission)
		}

		permissions := api.Group("/permissions")
		permissions.Use(middleware.AuthMiddleware(cfg), middleware.RoleMiddleware("admin"))
		{
			permissions.GET("", permissionController.GetPermissions)
			permissions.GET("/:id", permissionController.GetPermission)
			permissions.POST("", permissionController.CreatePermission)
			permissions.PUT("/:id", permissionController.UpdatePermission)
			permissions.DELETE("/:id", permissionController.DeletePermission)
		}
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "GoTest API is running",
		})
	})

	return r
}
