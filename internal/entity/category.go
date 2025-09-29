package entity

import "time"

type Category struct {
	ID        uint      `gorm:"primaryKey"`
	Nama      string    `gorm:"size:255;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time

	// Relasi
	Produk []Produk `gorm:"foreignKey:CategoryID"`
	Logs   []LogProduk `gorm:"foreignKey:CategoryID"`
}
