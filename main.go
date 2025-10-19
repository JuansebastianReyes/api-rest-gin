package main

import (
	"github.com/gin-gonic/gin"
	"github.com/JuansebastianReyes/api-rest-gin.git/routes"
)

func main() {
	router := gin.Default()
	
	// Registrar las rutas
	routes.RegisterRoutes(router)
	
	// Iniciar el servidor en el puerto 8080
	router.Run("localhost:8080")
}
