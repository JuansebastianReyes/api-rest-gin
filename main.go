package main

import (
	"github.com/JuansebastianReyes/api-rest-gin.git/routes"
	"github.com/JuansebastianReyes/api-rest-gin.git/until"
	"github.com/gin-gonic/gin"
)

func main() {

	router := gin.Default()

	// Registrar las rutas
	routes.RegisterRoutes(router)

	// Iniciar el servidor en el puerto 8080
	port := until.GetEnv("PORT")
	if port == "" {
		port = "8080"
	}
	router.Run(":" + port)
}
