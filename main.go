package main

import (
	"backend-gin/config"
	"backend-gin/controllers"
	_ "backend-gin/docs"
	"log"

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

	meja := r.Group("/meja")
	{
		meja.GET("", controllers.GetMeja(db))
		meja.POST("", controllers.TambahMeja(db))
	}

	pesanan := r.Group("/pesanan")
	{
		pesanan.GET("", controllers.GetPesanan(db))
		pesanan.GET("/:id", controllers.GetPesananByID(db))
		pesanan.POST("", controllers.BuatPesanan(db))
		pesanan.PATCH("/:id/status", controllers.UpdateStatusPesanan(db))
		pesanan.PATCH("/:id/bayar", controllers.BayarPesanan(db))
	}

	log.Println("server berjalan normal")
	r.Run(":8080")
}