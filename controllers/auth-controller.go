package controllers

import (
	"backend-gin/models"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Register godoc
// @Summary      Daftarkan akun staf / admin baru
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      models.RegisterInput  true  "Data Akun Baru"
// @Success      201      {object}  map[string]interface{}
// @Router       /auth/register [post]
func Register(db *gorm.DB) gin.HandlerFunc {
	return  func(ctx *gin.Context) {
		var input models.RegisterInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": "input tidak valid: " + err.Error()})
			return
		}

		hashPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": "gagal mengenkripsi password"})
			return
		}

		role := input.Role
		if role == "" {
			role = "kasir"
		}

		user := models.User{
			Nama: strings.TrimSpace(input.Nama),
			Username: strings.ToLower(strings.TrimSpace(input.Username)),
			Password: string(hashPassword),
			Role: role,
		}

		if err := db.Create(&user).Error; err != nil {
			if strings.Contains(err.Error(), "UNIQUE") {
				ctx.JSON(http.StatusConflict, gin.H{"pesan": "username sudah digunakan"})
				return
			}
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": "gagal membuat akun"})
			return
		}

		ctx.JSON(http.StatusCreated, gin.H{
			"pesan": "Akun berhasi dibuat",
			"data": user,
		})
	}
}

// Login godoc
// @Summary      Login staf / admin untuk mendapatkan JWT Token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      models.LoginInput  true  "Username dan Password"
// @Success      200      {object}  map[string]interface{}
// @Router       /auth/login [post]
func Login(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var input models.LoginInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"pesan": "Username sama password wajib di isi"})
			return
		}

		var user models.User
		username := strings.ToLower(strings.TrimSpace(input.Username))
		if err := db.Where("username = ?", username).First(&user).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.JSON(http.StatusUnauthorized, gin.H{"pesan": "Username atau Password salah"})
				return
			}
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": "Terjadi Kesalahan Server"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"pesan": "Username atau Password salah"})
			return
		}

		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			secret = "default_secret_key"
		}

		claims := jwt.MapClaims {
			"user_id": user.ID,
			"username": user.Username,
			"role": user.Role,
			"exp": time.Now().Add(24 * time.Hour).Unix(),
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString([]byte(secret))
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal membuat token" + err.Error()})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"pesan": "Login Berhasil",
			"token": tokenString,
			"user": user,
		})
	}
}
