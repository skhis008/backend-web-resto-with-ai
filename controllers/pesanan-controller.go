package controllers

import (
	"backend-gin/models"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	qrcode "github.com/skip2/go-qrcode"
	"gorm.io/gorm"
)

// GetPesanan godoc
// @Summary      Ambil semua daftar pesanan (untuk Dapur & Kasir)
// @Tags         Pesanan
// @Produce      json
// @Param        status_pesanan  query     string  false  "Filter status dapur (pending / dimasak / selesai)"
// @Param        status_bayar    query     string  false  "Filter status bayar (belum_bayar / lunas)"
// @Success      200             {object}  map[string]interface{}
// @Router       /pesanan [get]
func GetPesanan(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var daftarPesanan []models.Pesanan

		statusPesanan := strings.ToLower(strings.TrimSpace(ctx.Query("status_pesanan")))
		statusBayar := strings.ToLower(strings.TrimSpace(ctx.Query("status_bayar")))

		query := db.Preload("Meja").Preload("Items.Menu")

		if statusPesanan != "" {
			query = query.Where("status_pesanan = ?", statusPesanan)
		}
		if statusBayar != "" {
			query = query.Where("status_bayar = ?", statusBayar)
		}

		if err := query.Order("id DESC").Find(&daftarPesanan).Error; err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal mengambil data pesanan"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    daftarPesanan,
		})
	}
}

// GetPesananByID godoc
// @Summary      Ambil detail satu pesanan / struk
// @Tags         Pesanan
// @Produce      json
// @Param        id   path      int  true  "ID Pesanan"
// @Success      200  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]string
// @Router       /pesanan/{id} [get]
func GetPesananByID(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, err := strconv.Atoi(ctx.Param("id"))
		if err != nil || id <= 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": "ID pesanan tidak valid"})
			return
		}

		var pesanan models.Pesanan
		if err := db.Preload("Meja").Preload("Items.Menu").First(&pesanan, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.JSON(http.StatusNotFound, gin.H{"pesan": "Pesanan tidak ditemukan"})
				return
			}
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal mengambil detail pesanan"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    pesanan,
		})
	}
}

// BuatPesanan godoc
// @Summary      Buat pesanan baru
// @Description  Memvalidasi meja kosong, menghitung total harga dari DB, dan mengubah status meja menjadi terisi
// @Tags         Pesanan
// @Accept       json
// @Produce      json
// @Param        pesanan  body      models.PesananInput  true  "Data Pesanan Baru"
// @Success      201      {object}  map[string]interface{}
// @Failure      400      {object}  map[string]string
// @Router       /pesanan [post]
func BuatPesanan(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var input models.PesananInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": "Input pesanan tidak valid: " + err.Error()})
			return
		}

		tipePesanan := strings.ToLower(strings.TrimSpace(input.TipePesanan))
		if tipePesanan == "" {
			tipePesanan = "dine_in"
		}
		if tipePesanan != "dine_in" && tipePesanan != "takeaway" {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": "Tipe pesanan harus dine_in atau takeaway"})
			return
		}

		var pesananBaru models.Pesanan

		err := db.Transaction(func(tx *gorm.DB) error {
			// 1. Cek ketersediaan meja untuk dine-in
			var meja models.Meja
			if tipePesanan == "dine_in" {
				if input.MejaID == 0 {
					return errors.New("meja wajib dipilih untuk pesanan dine-in")
				}
				if err := tx.First(&meja, input.MejaID).Error; err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						return errors.New("meja tidak ditemukan")
					}
					return err
				}

				if meja.Status != "kosong" {
					return fmt.Errorf("meja %s sedang terisi", meja.NomorMeja)
				}
			}

			var totalHarga float64
			var detailItems []models.DetailPesanan

			for _, item := range input.Items {
				var menu models.Menu
				if err := tx.First(&menu, item.MenuID).Error; err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						return fmt.Errorf("menu dengan ID %d tidak ditemukan", item.MenuID)
					}
					return err
				}

				if !menu.Tersedia {
					return fmt.Errorf("menu '%s' sedang habis", menu.Nama)
				}

				subtotal := menu.Harga * float64(item.Jumlah)
				totalHarga += subtotal

				detailItems = append(detailItems, models.DetailPesanan{
					MenuID:      menu.ID,
					Jumlah:      item.Jumlah,
					HargaSatuan: menu.Harga,
					Subtotal:    subtotal,
				})
			}

			pesananBaru = models.Pesanan{
				TipePesanan:   tipePesanan,
				NamaPelanggan: strings.TrimSpace(input.NamaPelanggan),
				TotalHarga:    totalHarga,
				StatusPesanan: "pending",
				StatusBayar:   "belum_bayar",
				Items:         detailItems,
			}
			if tipePesanan == "dine_in" {
				pesananBaru.MejaID = meja.ID
			}

			if err := tx.Create(&pesananBaru).Error; err != nil {
				return err
			}

			kodeQr := fmt.Sprintf("ORD-%s-%d", time.Now().Format("20060102"), pesananBaru.ID)
			if err := tx.Model(&pesananBaru).Update("kode_pesanan", kodeQr).Error; err != nil {
				return err
			}
			pesananBaru.KodePesanan = kodeQr

			if tipePesanan == "dine_in" {
				if err := tx.Model(&meja).Update("status", "terisi").Error; err != nil {
					return err
				}
			}

			return nil
		})

		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": err.Error()})
			return
		}

		db.Preload("Meja").Preload("Items.Menu").First(&pesananBaru, pesananBaru.ID)

		ctx.JSON(http.StatusCreated, gin.H{
			"pesan": "Pesanan berhasil dibuat",
			"data":  pesananBaru,
		})
	}
}

// UpdateStatusPesanan godoc
// @Summary      Update status masak dapur
// @Description  Mengubah status pesanan menjadi dimasak atau selesai
// @Tags         Dapur
// @Accept       json
// @Produce      json
// @Param        id      path      int                       true  "ID Pesanan"
// @Param        status  body      models.UpdateStatusInput  true  "Status Baru (dimasak / selesai)"
// @Success      200     {object}  map[string]interface{}
// @Failure      400     {object}  map[string]string
// @Router       /pesanan/{id}/status [patch]
func UpdateStatusPesanan(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, err := strconv.Atoi(ctx.Param("id"))
		if err != nil || id <= 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": "ID pesanan tidak valid"})
			return
		}

		var input models.UpdateStatusInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": "Status harus diisi 'dimasak' atau 'selesai'"})
			return
		}

		var pesanan models.Pesanan
		if err := db.First(&pesanan, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.JSON(http.StatusNotFound, gin.H{"pesan": "Pesanan tidak ditemukan"})
				return
			}
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal mencari pesanan"})
			return
		}

		if err := db.Model(&pesanan).Update("status_pesanan", input.StatusPesanan).Error; err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal memperbarui status dapur"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"pesan": "Status pesanan diperbarui menjadi " + input.StatusPesanan,
			"data":  pesanan,
		})
	}
}

// BayarPesanan godoc
// @Summary      Pelunasan pembayaran pesanan
// @Description  Mengubah status bayar menjadi lunas dan mengembalikan status meja menjadi kosong
// @Tags         Pembayaran
// @Produce      json
// @Param        id   path      int  true  "ID Pesanan"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]string
// @Router       /pesanan/{id}/bayar [patch]
func BayarPesanan(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, err := strconv.Atoi(ctx.Param("id"))
		if err != nil || id <= 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": "ID pesanan tidak valid"})
			return
		}

		var pesanan models.Pesanan

		err = db.Transaction(func(tx *gorm.DB) error {
			if err := tx.First(&pesanan, id).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("pesanan tidak ditemukan")
				}
				return err
			}

			if pesanan.StatusBayar == "lunas" {
				return errors.New("pesanan ini sudah dibayar sebelumnya")
			}

			if err := tx.Model(&pesanan).Updates(map[string]interface{}{
				"status_bayar":   "lunas",
				"status_pesanan": "selesai",
			}).Error; err != nil {
				return err
			}

			if pesanan.MejaID > 0 {
				if err := tx.Model(&models.Meja{}).Where("id = ?", pesanan.MejaID).Update("status", "kosong").Error; err != nil {
					return err
				}
			}

			return nil
		})

		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": err.Error()})
			return
		}

		db.Preload("Meja").Preload("Items.Menu").First(&pesanan, pesanan.ID)

		pesan := "Pembayaran lunas"
		if pesanan.MejaID > 0 {
			pesan = "Pembayaran lunas, meja kini kosong kembali"
		}

		ctx.JSON(http.StatusOK, gin.H{
			"pesan": pesan,
			"data":  pesanan,
		})
	}
}

// GenerateQRMeja godoc
// @Summary      Generate gambar QR Code untuk meja restoran
// @Description  Menghasilkan gambar PNG QR Code berisi link pemesanan dengan parameter meja_id
// @Tags         Meja
// @Produce      image/png
// @Param        id   path      int  true  "ID Meja"
// @Success      200  {file}    binary
// @Router       /meja/{id}/qr [get]
func GenerateQRMeja(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, err := strconv.Atoi(ctx.Param("id"))
		if err != nil || id <= 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": "ID tidak valid"})
			return
		}

		var meja models.Meja
		if err := db.First(&meja, id).Error; err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{"pesan": "Nomor meja tidak ditemukan"})
			return
		}

		URL_Frontend := os.Getenv("URL_FRONTEND")
		if URL_Frontend == "" {
			URL_Frontend = "http://localhost:5173"
		}
		qrContent := fmt.Sprintf("%s/order?meja_id=%d&nomor_meja=%s", URL_Frontend, meja.ID, meja.NomorMeja)

		pngBytes, err := qrcode.Encode(qrContent, qrcode.Medium, 256)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal membuat qr code"})
			return
		}

		ctx.Data(http.StatusOK, "image/png", pngBytes)
	}
}

// GenerateQRPesanan godoc
// @Summary      Generate gambar QR Code untuk nomor pesanan
// @Description  Menghasilkan gambar PNG QR Code berisi kode pesanan untuk ditunjukkan ke kasir atau tracking
// @Tags         Pesanan
// @Produce      image/png
// @Param        id   path      int  true  "ID Pesanan"
// @Success      200  {file}    binary
// @Router       /pesanan/{id}/qr [get]
func GenerateQRPesanan(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, err := strconv.Atoi(ctx.Param("id"))
		if err != nil || id <= 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": "ID pesanan tidak valid"})
			return
		}

		var pesanan models.Pesanan
		if err := db.First(&pesanan, id).Error; err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{"pesan": "Pesanan tidak ditemukan"})
			return
		}

		pngBytes, err := qrcode.Encode(pesanan.KodePesanan, qrcode.Medium, 256)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal membuat qr code pesanan"})
			return
		}

		ctx.Data(http.StatusOK, "image/png", pngBytes)
	}
}

// TrackPesanan godoc
// @Summary      Cek status pesanan berdasarkan kode pesanan (hasil scan QR)
// @Tags         Pesanan
// @Produce      json
// @Param        kode  path      string  true  "Kode Pesanan (contoh: ORD-20261211-1)"
// @Success      200   {object}  map[string]interface{}
// @Router       /pesanan/track/{kode} [get]
func TrackPesanan(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		kode := strings.ToUpper(strings.TrimSpace(ctx.Param("kode")))

		var pesanan models.Pesanan
		if err := db.Preload("Meja").Preload("Items.Menu").Where("kode_pesanan = ?", kode).First(&pesanan).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.JSON(http.StatusNotFound, gin.H{"pesan": "Nomor pesanan tidak ditemukan"})
				return
			}
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal mencari pesanan"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    pesanan,
		})
	}
}
