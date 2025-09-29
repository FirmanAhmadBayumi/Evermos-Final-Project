package repository

import (
	"mini_project/internal/entity"

	"gorm.io/gorm"
)

type ProdukRepository interface {
	Create(produk *entity.Produk) error
	GetAll() ([]entity.Produk, error)
	GetByID(id uint) (*entity.Produk, error)
	Update(produk *entity.Produk) error
	Delete(id uint) error
}

type produkRepository struct {
	db *gorm.DB
}

func NewProdukRepository(db *gorm.DB) ProdukRepository {
	return &produkRepository{db}
}

func (r *produkRepository) Create(produk *entity.Produk) error {
	return r.db.Create(produk).Error
}

func (r *produkRepository) GetAll() ([]entity.Produk, error) {
	var produks []entity.Produk
	err := r.db.Preload("Toko").Preload("Category").Preload("FotoProduk").Find(&produks).Error
	return produks, err
}

func (r *produkRepository) GetByID(id uint) (*entity.Produk, error) {
	var produk entity.Produk
	err := r.db.Preload("Toko").Preload("Category").Preload("FotoProduk").First(&produk, id).Error
	if err != nil {
		return nil, err
	}
	return &produk, nil
}

func (r *produkRepository) Update(produk *entity.Produk) error {
	return r.db.Save(produk).Error
}

func (r *produkRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Produk{}, id).Error
}