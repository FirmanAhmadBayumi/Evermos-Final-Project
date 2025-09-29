package entity

import "time"

type Alamat struct {
	ID           uint      `gorm:"primaryKey"`
	UserID       uint      `gorm:"not null"`
	JudulAlamat  string    `gorm:"size:255"`
	NamaPenerima string    `gorm:"size:255"`
	NoTelp       string    `gorm:"size:255"`
	DetailAlamat string    `gorm:"size:255"`
	CreatedAt    time.Time
	UpdatedAt    time.Time

	// Relasi
	User *User `gorm:"foreignKey:UserID"`
}
