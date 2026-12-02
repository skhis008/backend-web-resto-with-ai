package controllers

import (
	"backend-gin/models"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetMenu godoc
// @Summary      Ambil semua daftar menu
// @Tags         Menu
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /menu [get]
func GetMenu(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var daftarMenu []models.Menu

		if err := db.Find(&daftarMenu).Error; err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": "gagal mendapatkan data"})
			return 
		} 

		ctx.JSON(http.StatusOK, gin.H{
			"pesan": "data berhasil di ambil",
			"data": daftarMenu,
		})
	}
}

// TambahMenu godoc
// @Summary      Tambah menu baru
// @Description  Menambahkan item makanan atau minuman baru ke database
// @Tags         Menu
// @Accept       json
// @Produce      json
// @Param        menu  body      models.Menu  true  "Data Menu Baru"
// @Success      201   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]string
// @Router       /menu [post]
func TambahMenu(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var input models.Menu

		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"pesan": "JSON tidak valid",
			})
			return
		}

		input.Nama = strings.TrimSpace(input.Nama)

		if len(input.Nama) < 3 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"pesan": "Nama minimal 3 huruf",
			})
			return
		}

		if input.Harga <= 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"pesan": "Harga harus lebih dari 0",
			})
			return
		}

		var menu models.Menu

		err := db.Where("nama = ?", input.Nama).First(&menu).Error

		if err == nil {
			ctx.JSON(http.StatusConflict, gin.H{
				"pesan": "Menu sudah terdaftar",
			})
			return
		}

		menu = models.Menu{
			Nama:     input.Nama,
			Kategori: input.Kategori,
			Harga:    input.Harga,
			Tersedia: true,
		}

		if err := db.Create(&menu).Error; err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"pesan": "Gagal menyimpan menu",
			})
			return
		}

		ctx.JSON(http.StatusCreated, gin.H{
			"pesan": "Menu berhasil ditambahkan",
			"data":  menu,
		})
	}
}

// UpdateMenu godoc
// @Summary      Ubah data menu
// @Description  Memperbarui nama, kategori, atau harga menu berdasarkan ID
// @Tags         Menu
// @Accept       json
// @Produce      json
// @Param        id    path      int          true  "ID Menu"
// @Param        menu  body      models.Menu  true  "Data Menu yang Diperbarui"
// @Success      200   {object}  map[string]interface{}
// @Failure      404   {object}  map[string]string
// @Router       /menu/{id} [put]
func UbahMenu(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id := ctx.Param("id")
		var menu models.Menu

		if err := db.First(&menu, id).Error; err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{"pesan": "menu tidak ditemukan"})
		}

		var input models.Menu
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": "gagal mengubah menu"})
			return 
		}

		db.Model(&menu).Updates(input)
		ctx.JSON(http.StatusOK, gin.H{"pesan": "data berhasil diupdate"})
	}
}

// DeleteMenu godoc
// @Summary      Hapus menu
// @Description  Menghapus data menu dari database berdasarkan ID
// @Tags         Menu
// @Produce      json
// @Param        id   path      int  true  "ID Menu"
// @Success      200  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /menu/{id} [delete]
func HapusMenu(db *gorm.DB) gin.HandlerFunc {
	return  func(ctx *gin.Context) {
		id := ctx.Param("id")

		result := db.Delete(&models.Menu{}, id)
		
		if result.RowsAffected == 0 {
			ctx.JSON(http.StatusNotFound, gin.H{"pesan": "Menu tidak ditemukan"})
			return 
		}
	}
}