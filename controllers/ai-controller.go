package controllers

import (
	"backend-gin/models"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/genai"
	"gorm.io/gorm"
)

type RekomendasiInput struct {
	Preferensi string `json:"preferensi" binding:"required,min=3"`
}

type UpsellInput struct {
	MenuIDs []uint `json:"menu_ids" binding:"required,min=1"`
}

type DeskripsiInput struct {
	Nama     string  `json:"nama" binding:"required,min=3"`
	Kategori string  `json:"kategori" binding:"required"`
	Harga    float64 `json:"harga" binding:"required,gt=0"`
}

type menuRekomendasiAI struct {
	MenuID            uint    `json:"menu_id"`
	NamaMenu          string  `json:"nama_menu"`
	Kategori          string  `json:"kategori"`
	Harga             float64 `json:"harga"`
	AlasanRekomendasi string  `json:"alasan_rekomendasi"`
}

type responsRekomendasiAI struct {
	SapaanAI      string               `json:"sapaan_ai"`
	Rekomendasi   []menuRekomendasiAI  `json:"rekomendasi"`
	TotalEstimasi float64              `json:"total_estimasi"`
}

var kataMinuman = map[string]bool{
	"minum": true, "minuman": true, "kopi": true, "teh": true, "jus": true,
	"cendol": true, "soda": true, "latte": true, "cappuccino": true,
	"mocktail": true, "smoothie": true, "air": true, "es": true, "gelas": true,
	"botol": true, "dingin": true, "boba": true, "milkshake": true,
}

var kataMakanan = map[string]bool{
	"makan": true, "makanan": true, "nasi": true, "ayam": true, "daging": true,
	"sapi": true, "kambing": true, "ikan": true, "udang": true, "mie": true,
	"mi": true, "bakso": true, "sate": true, "rendang": true, "goreng": true,
	"bakar": true, "sayur": true, "gado": true, "camil": true, "camilan": true,
	"snack": true, "dessert": true, "pencuci": true, "kue": true, "pisang": true,
	"tahu": true, "telur": true, "pedas": true, "gurih": true, "kenyang": true,
	"lauk": true, "porsi": true, "vegetarian": true, "vegan": true, "sarapan": true,
	"soto": true, "sup": true, "rawon": true, "lumpia": true, "pangsit": true,
}

func kataDariTeks(teks string) map[string]bool {
	hasil := map[string]bool{}
	lower := strings.ToLower(teks)
	lower = strings.ReplaceAll(lower, "-", " ")
	for _, kata := range strings.FieldsFunc(lower, func(r rune) bool {
		return !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'))
	}) {
		hasil[kata] = true
	}
	return hasil
}

func deteksiJenisMenu(preferensi string) (makanan bool, minuman bool) {
	kata := kataDariTeks(preferensi)
	lower := strings.ToLower(preferensi)

	for k := range kataMinuman {
		if kata[k] {
			minuman = true
			break
		}
	}
	for k := range kataMakanan {
		if kata[k] {
			makanan = true
			break
		}
	}

	if strings.Contains(lower, "makan malam") || strings.Contains(lower, "makan siang") || strings.Contains(lower, "makan pagi") {
		makanan = true
	}
	if strings.Contains(lower, "makanan dan minuman") || strings.Contains(lower, "makan minum") {
		makanan = false
		minuman = false
	}

	return
}

func menuAdalahMinuman(kategori string) bool {
	return strings.Contains(strings.ToLower(kategori), "minum")
}

func saringKandidatMenu(daftar []models.Menu, preferensi string) []models.Menu {
	makanan, minuman := deteksiJenisMenu(preferensi)
	if !makanan && !minuman {
		return daftar
	}
	if makanan && minuman {
		return daftar
	}

	hasil := make([]models.Menu, 0, len(daftar))
	for _, menu := range daftar {
		isMinuman := menuAdalahMinuman(menu.Kategori)
		if minuman && !makanan && isMinuman {
			hasil = append(hasil, menu)
		}
		if makanan && !minuman && !isMinuman {
			hasil = append(hasil, menu)
		}
	}

	if len(hasil) == 0 {
		return daftar
	}
	return hasil
}

func rapikanHasilRekomendasi(hasil *responsRekomendasiAI, kandidat []models.Menu, preferensi string) *responsRekomendasiAI {
	if hasil == nil {
		return nil
	}

	petaMenu := make(map[uint]models.Menu, len(kandidat))
	for _, menu := range kandidat {
		petaMenu[menu.ID] = menu
	}

	bersih := make([]menuRekomendasiAI, 0, 3)
	sudahAda := map[uint]bool{}
	for _, rekomendasi := range hasil.Rekomendasi {
		menu, ada := petaMenu[rekomendasi.MenuID]
		if !ada || sudahAda[menu.ID] {
			continue
		}
		sudahAda[menu.ID] = true
		alasan := strings.TrimSpace(rekomendasi.AlasanRekomendasi)
		if alasan == "" {
			alasan = "Pilihan dari dapur kami yang sesuai dengan permintaan Anda."
		}
		bersih = append(bersih, menuRekomendasiAI{
			MenuID:            menu.ID,
			NamaMenu:          menu.Nama,
			Kategori:          menu.Kategori,
			Harga:             menu.Harga,
			AlasanRekomendasi: alasan,
		})
		if len(bersih) == 3 {
			break
		}
	}

	if len(bersih) == 0 {
		for i, menu := range kandidat {
			if i == 3 {
				break
			}
			bersih = append(bersih, menuRekomendasiAI{
				MenuID:            menu.ID,
				NamaMenu:          menu.Nama,
				Kategori:          menu.Kategori,
				Harga:             menu.Harga,
				AlasanRekomendasi: "Pilihan dari dapur kami yang paling sesuai dengan permintaan Anda.",
			})
		}
	}

	total := 0.0
	for _, item := range bersih {
		total += item.Harga
	}

	hasil.Rekomendasi = bersih
	hasil.TotalEstimasi = total
	if strings.TrimSpace(hasil.SapaanAI) == "" {
		hasil.SapaanAI = "Ini rekomendasi yang paling sesuai dengan permintaan Anda."
	}

	return hasil
}

func getGeminiClient(ctx *gin.Context) (*genai.Client, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY belum diatur di file .env")
	}
	return genai.NewClient(ctx.Request.Context(), &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
}

func generateWithFallback(
	ctx context.Context,
	client *genai.Client,
	contents []*genai.Content,
	config *genai.GenerateContentConfig,
) (*genai.GenerateContentResponse, error) {
	modelsToTry := []string{
		"gemini-3.5-flash-lite",
		"gemini-3.5-flash",
		"gemini-3-flash-preview",
	}

	var lastErr error
	for _, modelName := range modelsToTry {
		for attempt := 1; attempt <= 3; attempt++ {
			resp, err := client.Models.GenerateContent(ctx, modelName, contents, config)
			if err == nil {
				return resp, nil
			}
			lastErr = err

			errMsg := err.Error()
			isRetryable := strings.Contains(errMsg, "503") ||
				strings.Contains(errMsg, "UNAVAILABLE") ||
				strings.Contains(errMsg, "429") ||
				strings.Contains(errMsg, "RESOURCE_EXHAUSTED") ||
				strings.Contains(errMsg, "404") ||
				strings.Contains(errMsg, "NOT_FOUND")

			if !isRetryable {
				return nil, err
			}

			if strings.Contains(errMsg, "404") || strings.Contains(errMsg, "NOT_FOUND") {
				break
			}

			time.Sleep(time.Duration(attempt) * 800 * time.Millisecond)
		}
	}

	return nil, lastErr
}

func handleAIError(ctx *gin.Context, prefix string, err error) {
	errMsg := err.Error()
	if strings.Contains(errMsg, "503") || strings.Contains(errMsg, "UNAVAILABLE") {
		ctx.JSON(http.StatusServiceUnavailable, gin.H{
			"pesan": "Server AI sedang sibuk karena trafik tinggi, silakan coba beberapa detik lagi",
		})
		return
	}
	ctx.JSON(http.StatusInternalServerError, gin.H{
		"pesan": prefix + ": " + errMsg,
	})
}

// RekomendasiMenuAI godoc
// @Summary      Rekomendasi menu cerdas berbasis AI
// @Description  Memilihkan maksimal 3 menu dari database yang cocok dengan mood, selera, atau budget pelanggan
// @Tags         AI
// @Accept       json
// @Produce      json
// @Param        request  body      RekomendasiInput  true  "Preferensi pelanggan"
// @Success      200      {object}  map[string]interface{}
// @Router       /ai/rekomendasi [post]
func RekomendasiMenuAI(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var input RekomendasiInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": "Tulis preferensi menu minimal 3 karakter"})
			return
		}

		var menuTersedia []models.Menu
		if err := db.Where("tersedia = ?", true).Find(&menuTersedia).Error; err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal membaca data menu"})
			return
		}
		if len(menuTersedia) == 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": "Saat ini belum ada menu yang tersedia"})
			return
		}

		kandidatMenu := saringKandidatMenu(menuTersedia, input.Preferensi)
		if len(kandidatMenu) == 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": "Tidak ada menu yang cocok dengan permintaan Anda"})
			return
		}

		client, err := getGeminiClient(ctx)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": err.Error()})
			return
		}

		menuJSON, _ := json.Marshal(kandidatMenu)
		prompt := fmt.Sprintf(`Kamu adalah pelayan AI restoran yang ramah dan cerdas.
Tugasmu memilihkan maksimal 3 menu terbaik HANYA dari daftar menu yang tersedia di bawah ini.

Aturan ketat:
1. DILARANG mengarang nama menu atau ID yang tidak ada di daftar.
2. Hasil harus sesuai dengan permintaan pelanggan. Jika pelanggan menyebut makanan, jangan pilih minuman. Jika menyebut minuman, jangan pilih makanan.
3. Perhatikan kategori menu. Jangan mencampur makanan dan minuman kecuali pelanggan meminta keduanya.
4. Perhatikan batasan budget, pantangan, rasa, atau suasana hati pelanggan.
5. Hitung total_estimasi dari seluruh menu yang direkomendasikan.

Permintaan Pelanggan: "%s"
Daftar Menu Tersedia: %s`, input.Preferensi, string(menuJSON))

		schema := &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"sapaan_ai": {
					Type:        genai.TypeString,
					Description: "Sapaan ramah pelayan AI sesuai konteks pelanggan",
				},
				"rekomendasi": {
					Type: genai.TypeArray,
					Items: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"menu_id":            {Type: genai.TypeInteger},
							"nama_menu":          {Type: genai.TypeString},
							"harga":              {Type: genai.TypeNumber},
							"alasan_rekomendasi": {Type: genai.TypeString},
						},
						Required: []string{"menu_id", "nama_menu", "harga", "alasan_rekomendasi"},
					},
				},
				"total_estimasi": {Type: genai.TypeNumber},
			},
			Required: []string{"sapaan_ai", "rekomendasi", "total_estimasi"},
		}

		temp := float32(0.4)
		resp, err := generateWithFallback(ctx.Request.Context(), client, genai.Text(prompt), &genai.GenerateContentConfig{
			ResponseMIMEType: "application/json",
			ResponseSchema:   schema,
			Temperature:      &temp,
		})
		if err != nil {
			handleAIError(ctx, "Gagal memproses rekomendasi AI", err)
			return
		}

		var hasil responsRekomendasiAI
		if err := json.Unmarshal([]byte(resp.Text()), &hasil); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": "Format respons AI tidak valid"})
			return
		}

		hasilFinal := rapikanHasilRekomendasi(&hasil, kandidatMenu, input.Preferensi)

		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    hasilFinal,
		})
	}
}

// UpsellMenuAI godoc
// @Summary      Saran menu pelengkap otomatis (Upselling)
// @Description  Menyarankan 1 menu tambahan yang cocok berdasarkan isi keranjang pelanggan saat ini
// @Tags         AI
// @Accept       json
// @Produce      json
// @Param        request  body      UpsellInput  true  "Daftar ID menu yang sudah ada di keranjang"
// @Success      200      {object}  map[string]interface{}
// @Router       /ai/upsell [post]
func UpsellMenuAI(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var input UpsellInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": "Masukkan minimal 1 menu_ids"})
			return
		}

		var keranjang []models.Menu
		db.Where("id IN ?", input.MenuIDs).Find(&keranjang)

		var kandidatUpsell []models.Menu
		db.Where("tersedia = ? AND id NOT IN ?", true, input.MenuIDs).Find(&kandidatUpsell)

		if len(kandidatUpsell) == 0 {
			ctx.JSON(http.StatusOK, gin.H{
				"success": true,
				"data": gin.H{
					"pesan_penawaran": "Pesanan kamu sudah lengkap!",
					"menu_tambahan":   nil,
				},
			})
			return
		}

		client, err := getGeminiClient(ctx)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": err.Error()})
			return
		}

		keranjangJSON, _ := json.Marshal(keranjang)
		kandidatJSON, _ := json.Marshal(kandidatUpsell)

		prompt := fmt.Sprintf(`Pelanggan sudah memesan item berikut di keranjang: %s.
Pilih SATU menu pelengkap paling cocok (misalnya minuman segar jika baru pesan makanan berat, atau camilan pendamping) HANYA dari kandidat berikut: %s`,
			string(keranjangJSON), string(kandidatJSON))

		schema := &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"pesan_penawaran": {Type: genai.TypeString},
				"menu_tambahan": {
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"menu_id":            {Type: genai.TypeInteger},
						"nama_menu":          {Type: genai.TypeString},
						"harga":              {Type: genai.TypeNumber},
						"alasan_rekomendasi": {Type: genai.TypeString},
					},
					Required: []string{"menu_id", "nama_menu", "harga", "alasan_rekomendasi"},
				},
			},
			Required: []string{"pesan_penawaran", "menu_tambahan"},
		}

		temp := float32(0.5)
		resp, err := generateWithFallback(ctx.Request.Context(), client, genai.Text(prompt), &genai.GenerateContentConfig{
			ResponseMIMEType: "application/json",
			ResponseSchema:   schema,
			Temperature:      &temp,
		})
		if err != nil {
			handleAIError(ctx, "Gagal memproses upsell AI", err)
			return
		}

		var hasil map[string]interface{}
		if err := json.Unmarshal([]byte(resp.Text()), &hasil); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": "Format respons AI tidak valid"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    hasil,
		})
	}
}

// GenerateDeskripsiAI godoc
// @Summary      Buat deskripsi & tag rasa menu otomatis untuk Admin
// @Tags         AI
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body      DeskripsiInput  true  "Info menu baru"
// @Success      200      {object}  map[string]interface{}
// @Router       /ai/deskripsi [post]
func GenerateDeskripsiAI() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var input DeskripsiInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": "Input menu tidak valid"})
			return
		}

		client, err := getGeminiClient(ctx)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": err.Error()})
			return
		}

		prompt := fmt.Sprintf("Buatkan deskripsi singkat 1-2 kalimat yang menggugah selera dan tag karakteristik rasa untuk menu restoran berikut. Nama: %s, Kategori: %s, Harga: Rp%.0f",
			input.Nama, input.Kategori, input.Harga)

		schema := &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"deskripsi_menarik": {Type: genai.TypeString},
				"tag_rasa": {
					Type:  genai.TypeArray,
					Items: &genai.Schema{Type: genai.TypeString},
				},
			},
			Required: []string{"deskripsi_menarik", "tag_rasa"},
		}

		temp := float32(0.7)
		resp, err := generateWithFallback(ctx.Request.Context(), client, genai.Text(prompt), &genai.GenerateContentConfig{
			ResponseMIMEType: "application/json",
			ResponseSchema:   schema,
			Temperature:      &temp,
		})
		if err != nil {
			handleAIError(ctx, "Gagal membuat deskripsi AI", err)
			return
		}

		var hasil map[string]interface{}
		if err := json.Unmarshal([]byte(resp.Text()), &hasil); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": "Format respons AI tidak valid"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    hasil,
		})
	}
}
