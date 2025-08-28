package main

import (
	"github.com/gin-gonic/gin"
	"url-shortener/config" // this is my config file
	"url-shortener/routes" // this is my routes folder
	"url-shortener/models"
)


func main() {
	config.ConnectPosgres();
	config.ConnectRedis();


	config.DB.AutoMigrate(&models.URL{})

	r := gin.Default();

	routes.RegisterRoutes(r)

	r.Run(":8080")
}
