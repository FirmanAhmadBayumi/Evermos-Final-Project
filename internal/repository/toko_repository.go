package repository

import (
	"gorm.io/gorm"
	"mini_project/internal/entity"
)

type TokoRepository interface {
	Create(toko *entity.Toko) error
	FindAll() ([]entity.Toko, error)
	FindByID(id uint) (entity.Toko, error)
	Update(toko *entity.Toko) error
	Delete(id uint) error
}

type tokoRepository struct {
	db *gorm.DB
}

func NewTokoRepository(db *gorm.DB) TokoRepository {
	return &tokoRepository{db}
}

func (r *tokoRepository) Create(toko *entity.Toko) error {
	return r.db.Create(toko).Error
}

func (r *tokoRepository) FindAll() ([]entity.Toko, error) {
	var tokos []entity.Toko
	err := r.db.Find(&tokos).Error
	return tokos, err
}

func (r *tokoRepository) FindByID(id uint) (entity.Toko, error) {
	var toko entity.Toko
	err := r.db.First(&toko, id).Error
	return toko, err
}

func (r *tokoRepository) Update(toko *entity.Toko) error {
	return r.db.Save(toko).Error
}

func (r *tokoRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Toko{}, id).Error
}