package models

import (
	"time"

	"gorm.io/gorm"
)

// 1. Tabel Menu Makanan & Minuman
type Menu struct {
	ID       uint    `gorm:"primaryKey" json:"id"`
	Nama     string  `gorm:"type:varchar(100);not null" json:"nama" binding:"required"`
	Kategori string  `gorm:"type:varchar(50)" json:"kategori" binding:"required"` // Misal: Makanan, Minuman
	Harga    float64 `gorm:"not null" json:"harga" binding:"required"`
	Tersedia bool    `gorm:"default:true" json:"tersedia"`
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
	MejaID        uint            `json:"meja_id" binding:"required"`
	Meja          Meja            `gorm:"foreignKey:MejaID" json:"meja,omitempty"`
	NamaPelanggan string          `gorm:"type:varchar(100)" json:"nama_pelanggan"`
	TotalHarga    float64         `json:"total_harga"`
	StatusBayar   string          `gorm:"type:varchar(20);default:'belum_bayar'" json:"status_bayar"` // belum_bayar / lunas
	Items         []DetailPesanan `gorm:"foreignKey:PesananID" json:"items" binding:"required"`
	CreatedAt     time.Time       `json:"created_at"`
}

// 4. Tabel Rincian Item per Pesanan
type DetailPesanan struct {
	ID        uint    `gorm:"primaryKey" json:"id"`
	PesananID uint    `json:"pesanan_id"`
	MenuID    uint    `json:"menu_id" binding:"required"`
	Menu      Menu    `gorm:"foreignKey:MenuID" json:"menu,omitempty"`
	Jumlah    int     `gorm:"not null" json:"jumlah" binding:"required"`
	Subtotal  float64 `json:"subtotal"`
}