package entity

import "time"

type DetailTrx struct {
	ID          uint      `gorm:"primaryKey"`
	TrxID       uint
	LogProdukID uint
	TokoID      uint
	Kuantitas   int
	HargaTotal  int
	CreatedAt   time.Time
	UpdatedAt   time.Time

	// Relasi
	Trx      *Trx      `gorm:"foreignKey:TrxID"`
	LogProduk *LogProduk `gorm:"foreignKey:LogProdukID"`
	Toko     *Toko     `gorm:"foreignKey:TokoID"`
}
