package repository

import (
	"mini_project/internal/entity"

	"gorm.io/gorm"
)

type KategoriRepository interface {
	Create(kategori *entity.Category) error
	GetAll() ([]entity.Category, error)
	Update(kategori *entity.Category) error
	Delete(id uint) error
	GetByID(id uint) (*entity.Category, error)
}

type kategoriRepository struct {
	db *gorm.DB
}

func NewKategoriRepository(db *gorm.DB) KategoriRepository {
	return &kategoriRepository{db}
}

func (r *kategoriRepository) Create(kategori *entity.Category) error {
	return r.db.Create(kategori).Error
}

func (r *kategoriRepository) GetAll() ([]entity.Category, error) {
	var kategoris []entity.Category
	err := r.db.Find(&kategoris).Error
	return kategoris, err
}

func (r *kategoriRepository) Update(kategori *entity.Category) error {
	return r.db.Save(kategori).Error
}

func (r *kategoriRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Category{}, id).Error
}

func (r *kategoriRepository) GetByID(id uint) (*entity.Category, error) {
	var kategori entity.Category
	err := r.db.First(&kategori, id).Error
	if err != nil {
		return nil, err
	}
	return &kategori, nil
}
