package main

import (
	"backend-gin/config"
	"backend-gin/controllers"
	"log"
	_ "backend-gin/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           API Restoran
// @version         1.0
// @description     Dokumentasi REST API Manajemen Restoran dengan Gin & GORM
// @host            localhost:8080
// @BasePath        /
func main() {
	db := config.ConnectDB()

	r := gin.Default()

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	menu := r.Group("/menu")
	{
		menu.GET("", controllers.GetMenu(db))
		menu.POST("", controllers.TambahMenu(db))
		menu.PUT("/:id", controllers.UbahMenu(db))
		menu.DELETE("/:id", controllers.HapusMenu(db))
	}

	log.Println("server berjalan normal")
	r.Run(":8080")
}