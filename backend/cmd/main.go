package main

import (
	// Tus imports de config, controllers, middleware, gin
	"myapp/config"
	"myapp/controllers"
	"myapp/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	if err := config.ConnectDB(); err != nil {
		// el healthcheck de compose lo maneja
	}

	router := gin.Default()

	// --- NUEVA CONFIGURACIÓN DE CORS (PERMISIVA PARA DESARROLLO) ---
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true // <-- Esta es la línea clave
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	router.Use(cors.New(config))


	// --- Rutas Públicas ---
	router.POST("/users", controllers.RegisterUser)
	router.POST("/login", controllers.LoginUser)

	// --- Grupo de Rutas Protegidas ---
	authRoutes := router.Group("/")
	authRoutes.Use(middleware.RequireAuth)
	{
		authRoutes.POST("/subscriptions", controllers.CreateSubscription)
		authRoutes.GET("/subscriptions", controllers.GetUserSubscriptions)
		authRoutes.DELETE("/subscriptions/:id", controllers.DeleteSubscription)
		authRoutes.POST("/categories", controllers.CreateCategory)
	}

	router.Run(":8080")
}