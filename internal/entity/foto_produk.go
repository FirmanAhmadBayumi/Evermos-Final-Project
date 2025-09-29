package entity

import "time"

type FotoProduk struct {
	ID        uint      `gorm:"primaryKey"`
	ProdukID  uint      `gorm:"not null"`
	Url       string    `gorm:"size:255"`
	CreatedAt time.Time
	UpdatedAt time.Time

	// Relasi
	Produk *Produk `gorm:"foreignKey:ProdukID"`
}
