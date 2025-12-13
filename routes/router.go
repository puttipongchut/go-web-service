package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/puttipongchut/go-web-service/controller"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	// test route
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	router.GET("/places", controller.GetPlaces)
	router.GET("/places/:id", controller.GetPlaceByID)
	router.POST("/places", controller.PostPlace)
	router.DELETE("/places/:id", controller.DeletePlace)

	return router
}