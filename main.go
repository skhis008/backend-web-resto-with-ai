package main

import (
	"backend-gin/config"
	"backend-gin/controllers"
	_ "backend-gin/docs"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           API Restoran + SmartMenu AI
// @version         1.0
// @description     REST API Manajemen Restoran & Rekomendasi Menu AI dengan Gin, GORM, dan Gemini
// @host            localhost:8080
// @BasePath        /
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Peringatan: file .env tidak ditemukan, membaca dari environment system")
	}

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

	ai := r.Group("/ai")
	{
		ai.POST("/rekomendasi", controllers.RekomendasiMenuAI(db))
		ai.POST("/upsell", controllers.UpsellMenuAI(db))
		ai.POST("/deskripsi", controllers.GenerateDeskripsiAI())
	}

	log.Println("server berjalan normal di http://localhost:8080")
	r.Run(":8080")
}