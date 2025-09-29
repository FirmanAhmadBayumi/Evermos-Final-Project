package routes

import (
	"mini_project/internal/handler"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, 
    authHandler *handler.AuthHandler, 
    userHandler *handler.UserHandler, 
    tokoHandler *handler.TokoHandler, 
    alamatHandler *handler.AlamatHandler, 
    kategoriHandler *handler.KategoriHandler, 
    produkHandler *handler.ProdukHandler, 
    transaksiHandler *handler.TransaksiHandler) {
	api := app.Group("/api")

	// Auth
	api.Post("/register", authHandler.Register)
	api.Post("/login", authHandler.Login)

	// Wilayah
	wilayahHandler := handler.NewWilayahHandler()
	api.Get("/provinsi", wilayahHandler.GetProvinsi)
	api.Get("/kota/:id", wilayahHandler.GetKota)
	api.Get("/kecamatan/:id", wilayahHandler.GetKecamatan)
	api.Get("/kelurahan/:id", wilayahHandler.GetKelurahan)

	// Kelola akun
	api.Get("/users/:id", userHandler.GetProfile)
	api.Put("/users/:id", userHandler.UpdateProfile)
	api.Delete("/users/:id", userHandler.DeleteAccount)

	// Service Toko
	api.Get("/tokos", tokoHandler.GetAllTokos)
	api.Get("/tokos/:id", tokoHandler.GetToko)
	api.Put("/tokos/:id", tokoHandler.UpdateToko)
	api.Delete("/tokos/:id", tokoHandler.DeleteToko)

	//Service Alamat
	app.Post("/alamat", alamatHandler.Create)
	app.Get("/alamat", alamatHandler.List)
	app.Put("/alamat/:id", alamatHandler.Update)
	app.Delete("/alamat/:id", alamatHandler.Delete)

	//Service Kategori (Only Admin = True)
	app.Post("/kategori", kategoriHandler.CreateKategori)
	app.Get("/kategori", kategoriHandler.GetAllKategori)
	app.Put("/kategori/:id", kategoriHandler.UpdateKategori)
	app.Delete("/kategori/:id", kategoriHandler.DeleteKategori)
}
