package config

import (
	"log"
	"os"

	"backend-gin/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func ConnectDB() *gorm.DB {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "resto.db"
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatal("gagal menghubungkan ke database: ", err)
	}

	err = db.AutoMigrate(
		&models.Menu{},
		&models.Meja{},
		&models.Pesanan{},
		&models.DetailPesanan{},
		&models.User{},
	)
	if err != nil {
		log.Fatal("gagal auto migrate: ", err)
	}

	if err := db.Model(&models.Pesanan{}).Where("tipe_pesanan IS NULL OR tipe_pesanan = ''").Update("tipe_pesanan", "dine_in").Error; err != nil {
		log.Println("peringatan: gagal mengisi tipe pesanan lama:", err)
	}

	log.Println("berhasil menghubungkan ke database:", dbPath)
	return db
}