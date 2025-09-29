package repository

import (
	"mini_project/internal/entity"

	"gorm.io/gorm"
)

type AlamatRepository interface {
	Create(alamat entity.Alamat) (entity.Alamat, error)
	GetByID(id uint) (entity.Alamat, error)
	GetByUser(userID uint, limit, offset int) ([]entity.Alamat, int64, error)
	Update(alamat entity.Alamat) (entity.Alamat, error)
	Delete(id uint) error
}

type alamatRepository struct {
	db *gorm.DB
}

func NewAlamatRepository(db *gorm.DB) AlamatRepository {
	return &alamatRepository{db}
}

func (r *alamatRepository) Create(alamat entity.Alamat) (entity.Alamat, error) {
	err := r.db.Create(&alamat).Error
	return alamat, err
}

func (r *alamatRepository) GetByID(id uint) (entity.Alamat, error) {
	var alamat entity.Alamat
	err := r.db.First(&alamat, id).Error
	return alamat, err
}

func (r *alamatRepository) GetByUser(userID uint, limit, offset int) ([]entity.Alamat, int64, error) {
	var alamat []entity.Alamat
	var total int64
	query := r.db.Where("user_id = ?", userID)
	query.Model(&entity.Alamat{}).Count(&total)
	err := query.Limit(limit).Offset(offset).Find(&alamat).Error
	return alamat, total, err
}

func (r *alamatRepository) Update(alamat entity.Alamat) (entity.Alamat, error) {
	err := r.db.Save(&alamat).Error
	return alamat, err
}

func (r *alamatRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Alamat{}, id).Error
}