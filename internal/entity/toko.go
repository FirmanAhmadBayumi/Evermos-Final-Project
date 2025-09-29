package entity

import "time"

type Toko struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"uniqueIndex;not null"`
	NamaToko  string    `gorm:"size:255;not null"`
	UrlFoto   string    `gorm:"size:255"`
	CreatedAt time.Time
	UpdatedAt time.Time

	// Relasi
	User    *User     `gorm:"foreignKey:UserID"`
	Produk  []Produk  `gorm:"foreignKey:TokoID"`
	Logs    []LogProduk `gorm:"foreignKey:TokoID"`
	Details []DetailTrx `gorm:"foreignKey:TokoID"`
}
