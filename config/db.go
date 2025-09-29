package config

import (
	"fmt"
	"log"

	"mini_project/internal/entity"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	LoadEnv()

	user := GetEnv("DB_USER", "root")
	pass := GetEnv("DB_PASS", "")
	host := GetEnv("DB_HOST", "127.0.0.1")
	port := GetEnv("DB_PORT", "3306")
	name := GetEnv("DB_NAME", "mini_project")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, pass, host, port, name)

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal konek database:", err)
	}

	// Auto migrate
	database.AutoMigrate(
		&entity.User{},
		&entity.Toko{},
		&entity.Alamat{},
		&entity.Category{},
		&entity.Produk{},
		&entity.FotoProduk{},
		&entity.LogProduk{},
		&entity.Trx{},
		&entity.DetailTrx{},
	)

	DB = database
	fmt.Println("✅ Database Connected & Migrated")
}
