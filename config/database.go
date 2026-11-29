package config

import (
	"log"

	"backend-gin/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func ConnectDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("resto.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("gagal menghubungkan ke database", err)
	}

	err = db.AutoMigrate(
		&models.Menu{},
		&models.Meja{},
		&models.Pesanan{},
		&models.DetailPesanan{},
	)

	if err != nil {
		log.Fatal("gagal auto migrate", err)
	}

	log.Println("berhasil menghubungkan ke database")
	return db
}