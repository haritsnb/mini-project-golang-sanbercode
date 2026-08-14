package main

import (
	"golang-gin/config"
	"golang-gin/service"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDatabase()

	route := gin.Default()

	route.POST("/bioskop", service.CreateBioskop)
	route.GET("/bioskop", service.GetAllBioskop)
	route.GET("/bioskop/:id", service.GetBioskopByID)
	route.PUT("/bioskop/:id", service.UpdateBioskop)
	route.DELETE("/bioskop/:id", service.DeleteBioskop)

	route.Run(":8081")
}
