package main

import (
	"fmt"
	"mini_project/config"
	"mini_project/internal/handler"
	"mini_project/internal/repository"
	"mini_project/internal/routes"
	"mini_project/internal/service"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	// konek DB
	config.ConnectDatabase()

	// ----- repositories -----
	userRepo := repository.NewUserRepository(config.DB)
	tokoRepo := repository.NewTokoRepository(config.DB)
	alamatRepo := repository.NewAlamatRepository(config.DB)
	kategoriRepo := repository.NewKategoriRepository(config.DB)
	produkRepo := repository.NewProdukRepository(config.DB)

	// repo untuk transaksi related
	trxRepo := repository.NewTransaksiRepository(config.DB)
	detailTrxRepo := repository.NewDetailTrxRepository(config.DB)
	logProdukRepo := repository.NewLogProdukRepository(config.DB)

	// ----- services -----
	userService := service.NewUserService(userRepo, tokoRepo)
	tokoService := service.NewTokoService(tokoRepo)
	alamatService := service.NewAlamatService(alamatRepo)
	kategoriService := service.NewKategoriService(kategoriRepo)

	// Produk service membutuhkan ProdukRepository + TokoRepository (agar tahu toko milik user)
	produkService := service.NewProdukService(produkRepo, tokoRepo)

	// Transaksi service membutuhkan trxRepo, detailTrxRepo, logProdukRepo
	trxService := service.NewTransaksiService(trxRepo, detailTrxRepo, logProdukRepo)

	// ----- handlers -----
	authHandler := handler.NewAuthHandler(userService)
	userHandler := handler.NewUserHandler(userService)
	tokoHandler := handler.NewTokoHandler(tokoService)
	alamatHandler := handler.NewAlamatHandler(alamatService)
	kategoriHandler := handler.NewKategoriHandler(kategoriService)
	produkHandler := handler.NewProdukHandler(produkService)
	trxHandler := handler.NewTransaksiHandler(trxService)

	// ----- routes -----
	// pastikan fungsi SetupRoutes menerima parameter sesuai urutan di bawah
	routes.SetupRoutes(app,
		authHandler,
		userHandler,
		tokoHandler,
		alamatHandler,
		kategoriHandler,
		produkHandler,
		trxHandler,
	)

	// run server
	if err := app.Listen(":8000"); err != nil {
		fmt.Println("Error starting server:", err)
	}

	fmt.Println("Program Berjalan")
}
