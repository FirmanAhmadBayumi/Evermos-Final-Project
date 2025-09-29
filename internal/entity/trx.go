package entity

import "time"

type Trx struct {
	ID              uint      `gorm:"primaryKey"`
	UserID          uint
	AlamatPengiriman uint
	HargaTotal      int
	KodeInvoice     string    `gorm:"size:255"`
	MethodBayar     string    `gorm:"size:255"`
	CreatedAt       time.Time
	UpdatedAt       time.Time

	// Relasi
	User    *User      `gorm:"foreignKey:UserID"`
	Alamat  *Alamat    `gorm:"foreignKey:AlamatPengiriman"`
	Details []DetailTrx `gorm:"foreignKey:TrxID"`
}
