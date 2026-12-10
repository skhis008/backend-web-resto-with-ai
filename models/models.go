package models

import (
	"time"

	"gorm.io/gorm"
)

// 1. Tabel Menu Makanan & Minuman
type Menu struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Nama      string         `gorm:"type:varchar(100);not null" json:"nama" binding:"required"`
	Kategori  string         `gorm:"type:varchar(50)" json:"kategori" binding:"required"` // Misal: Makanan, Minuman
	Harga     float64        `gorm:"not null" json:"harga" binding:"required"`
	Tersedia  bool           `gorm:"default:true" json:"tersedia"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// 2. Tabel Meja Restoran
type Meja struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	NomorMeja string `gorm:"type:varchar(10);unique;not null" json:"nomor_meja" binding:"required"`
	Status    string `gorm:"type:varchar(20);default:'kosong'" json:"status"` // kosong / terisi
}

// 3. Tabel Pesanan Utama (Header Transaksi)
type Pesanan struct {
	ID            uint            `gorm:"primaryKey" json:"id"`
	KodePesanan   string          `gorm:"type:varchar(30);uniqueIndex;not null" json:"kode_pesanan"`
	MejaID        uint            `json:"meja_id" binding:"required"`
	Meja          Meja            `gorm:"foreignKey:MejaID" json:"meja,omitempty"`
	NamaPelanggan string          `gorm:"type:varchar(100)" json:"nama_pelanggan"`
	TotalHarga    float64         `json:"total_harga"`
	StatusBayar   string          `gorm:"type:varchar(20);default:'belum_bayar'" json:"status_bayar"`
	StatusPesanan string          `gorm:"type:varchar(20);default:'pending'" json:"status_pesanan"`
	Items         []DetailPesanan `gorm:"foreignKey:PesananID" json:"items" binding:"required"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

// 4. Tabel Rincian Item per Pesanan
type DetailPesanan struct {
	ID          uint    `gorm:"primaryKey" json:"id"`
	PesananID   uint    `json:"pesanan_id"`
	MenuID      uint    `json:"menu_id" binding:"required"`
	Menu        Menu    `gorm:"foreignKey:MenuID" json:"menu,omitempty"`
	Jumlah      int     `gorm:"not null" json:"jumlah" binding:"required"`
	HargaSatuan float64 `gorm:"not null" json:"harga_satuan"`
	Subtotal    float64 `json:"subtotal"`
}

type ItemPesananInput struct {
	MenuID uint `json:"menu_id" binding:"required"`
	Jumlah int  `json:"jumlah" binding:"required,gt=0"`
}

type PesananInput struct {
	MejaID        uint               `json:"meja_id" binding:"required"`
	NamaPelanggan string             `json:"nama_pelanggan" binding:"required,min=2"`
	Items         []ItemPesananInput `json:"items" binding:"required,min=1,dive"`
}

type UpdateStatusInput struct {
	StatusPesanan string `json:"status_pesanan" binding:"required,oneof=dimasak selesai"`
}

type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `gorm:"type:varchar(100);not null" json:"nama"`
	Username  string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
	Password  string    `gorm:"not null" json:"-"`
	Role      string    `gorm:"type:varchar(20);default:'kasir'" json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type RegisterInput struct {
	Nama     string `json:"nama" binding:"required,min=3"`
	Username string `json:"username" binding:"required,min=3"`
	Password string `json:"password" binding:"required,min=6"`
	Role     string `json:"role" binding:"omitempty,oneof=admin kasir dapur"`
}

type LoginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}
