package entity

import "time"

type Produk struct {
	ID             uint      `gorm:"primaryKey"`
	NamaProduk     string    `gorm:"size:255;not null"`
	Slug           string    `gorm:"size:255"`
	HargaReseller  string    `gorm:"size:255"`
	HargaKonsumen  string    `gorm:"size:255"`
	Stok           int
	Deskripsi      string    `gorm:"type:text"`
	TokoID         uint
	CategoryID     uint
	CreatedAt      time.Time
	UpdatedAt      time.Time

	// Relasi
	Toko       *Toko       `gorm:"foreignKey:TokoID"`
	Category   *Category   `gorm:"foreignKey:CategoryID"`
	FotoProduk []FotoProduk `gorm:"foreignKey:ProdukID"`
}
