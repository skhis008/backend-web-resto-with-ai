package main

import (
	"backend-gin/config"
	"backend-gin/controllers"
	_ "backend-gin/docs"
	"backend-gin/middleware"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title                       API Restoran + SmartMenu AI
// @version                     1.0
// @description                 REST API Manajemen Restoran & Rekomendasi Menu AI dengan Gin, GORM, dan Gemini
// @host                        localhost:8080
// @BasePath                    /
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Peringatan: file .env tidak ditemukan, membaca dari environment system")
	}

	db := config.ConnectDB()

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	auth := r.Group("/auth")
	{
		auth.POST("/register", controllers.Register(db))
		auth.POST("/login", controllers.Login(db))
	}

	r.GET("/menu", controllers.GetMenu(db))
	r.GET("/meja", controllers.GetMeja(db))
	r.GET("/meja/:id/qr", controllers.GenerateQRMeja(db))
	r.POST("/pesanan", controllers.BuatPesanan(db))
	r.GET("/pesanan/:id/qr", controllers.GenerateQRPesanan(db))
	r.GET("/pesanan/track/:kode", controllers.TrackPesanan(db))

	ai := r.Group("/ai")
	{
		ai.POST("/rekomendasi", controllers.RekomendasiMenuAI(db))
		ai.POST("/upsell", controllers.UpsellMenuAI(db))
	}

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.POST("/menu", controllers.TambahMenu(db))
		protected.PUT("/menu/:id", controllers.UbahMenu(db))
		protected.DELETE("/menu/:id", controllers.HapusMenu(db))
		protected.POST("/ai/deskripsi", controllers.GenerateDeskripsiAI())
		protected.POST("/meja", controllers.TambahMeja(db))
		protected.GET("/pesanan", controllers.GetPesanan(db))
		protected.GET("/pesanan/:id", controllers.GetPesananByID(db))
		protected.PATCH("/pesanan/:id/status", controllers.UpdateStatusPesanan(db))
		protected.PATCH("/pesanan/:id/bayar", controllers.BayarPesanan(db))
	}

	log.Println("server berjalan normal di http://localhost:8080")
	r.Run(":8080")
}
