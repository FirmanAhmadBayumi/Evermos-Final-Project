package entity

import "time"

type User struct {
		ID        uint      `gorm:"primaryKey"`
		Nama      string    `gorm:"size:255;not null"`
		Password  string    `gorm:"size:255;not null"`
		NoTelp    string    `gorm:"size:255;unique;not null"`
		TanggalLahir time.Time
		JenisKelamin string `gorm:"size:50"`
		Tentang      string `gorm:"type:text"`
		Pekerjaan    string `gorm:"size:255"`
		Email        string `gorm:"size:255;unique;not null"`
		ProvinsiID   string `gorm:"size:255"`
		KotaID       string `gorm:"size:255"`
		IsAdmin      bool   `gorm:"default:false"`
		CreatedAt    time.Time
		UpdatedAt    time.Time

	// Relasi
	Toko   *Toko    `gorm:"foreignKey:UserID"`
	Alamat []Alamat `gorm:"foreignKey:UserID"`
	Trx    []Trx    `gorm:"foreignKey:UserID"`
}
