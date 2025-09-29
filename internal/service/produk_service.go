package service

import (
	"errors"
	"mini_project/internal/entity"
	"mini_project/internal/repository"
)

type ProdukService interface {
	CreateProduk(userID uint, produk entity.Produk) (*entity.Produk, error)
	GetAllProduk() ([]entity.Produk, error)
	GetByID(id uint) (*entity.Produk, error)
	UpdateProduk(userID, id uint, produk entity.Produk) (*entity.Produk, error)
	DeleteProduk(userID, id uint) error
}

type produkService struct {
	produkRepo repository.ProdukRepository
	tokoRepo   repository.TokoRepository
}

func NewProdukService(produkRepo repository.ProdukRepository, tokoRepo repository.TokoRepository) ProdukService {
	return &produkService{produkRepo, tokoRepo}
}

func (s *produkService) CreateProduk(userID uint, produk entity.Produk) (*entity.Produk, error) {
	// cek toko milik user
	toko, err := s.tokoRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("toko tidak ditemukan untuk user ini")
	}

	produk.TokoID = toko.ID
	err = s.produkRepo.Create(&produk)
	if err != nil {
		return nil, err
	}
	return &produk, nil
}

func (s *produkService) GetAllProduk() ([]entity.Produk, error) {
	return s.produkRepo.GetAll()
}

func (s *produkService) GetByID(id uint) (*entity.Produk, error) {
	return s.produkRepo.GetByID(id)
}

func (s *produkService) UpdateProduk(userID, id uint, produk entity.Produk) (*entity.Produk, error) {
	// pastikan produk milik toko user
	existing, err := s.produkRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	toko, err := s.tokoRepo.FindByID(userID)
	if err != nil || existing.TokoID != toko.ID {
		return nil, errors.New("tidak bisa update produk milik toko lain")
	}

	existing.NamaProduk = produk.NamaProduk
	existing.HargaReseller = produk.HargaReseller
	existing.HargaKonsumen = produk.HargaKonsumen
	existing.Stok = produk.Stok
	existing.Deskripsi = produk.Deskripsi
	existing.CategoryID = produk.CategoryID

	err = s.produkRepo.Update(existing)
	if err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *produkService) DeleteProduk(userID, id uint) error {
	existing, err := s.produkRepo.GetByID(id)
	if err != nil {
		return err
	}

	toko, err := s.tokoRepo.FindByID(userID)
	if err != nil || existing.TokoID != toko.ID {
		return errors.New("tidak bisa menghapus produk milik toko lain")
	}

	return s.produkRepo.Delete(id)
}