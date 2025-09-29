package entity

import "time"

type LogProduk struct {
	ID             uint      `gorm:"primaryKey"`
	ProdukID       uint
	NamaProduk     string    `gorm:"size:255"`
	Slug           string    `gorm:"size:255"`
	HargaReseller  string    `gorm:"size:255"`
	HargaKonsumen  string    `gorm:"size:255"`
	Deskripsi      string    `gorm:"type:text"`
	TokoID         uint
	CategoryID     uint
	CreatedAt      time.Time
	UpdatedAt      time.Time

	// Relasi
	Toko     *Toko     `gorm:"foreignKey:TokoID"`
	Category *Category `gorm:"foreignKey:CategoryID"`
	Details  []DetailTrx `gorm:"foreignKey:LogProdukID"`
}
