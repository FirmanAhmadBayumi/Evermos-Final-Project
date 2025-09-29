package repository

import (
	"mini_project/internal/entity"

	"gorm.io/gorm"
)

type LogProdukRepository interface {
	Create(log *entity.LogProduk) error
	GetByID(id uint) (*entity.LogProduk, error)
}

type logProdukRepository struct {
	db *gorm.DB
}

func NewLogProdukRepository(db *gorm.DB) LogProdukRepository {
	return &logProdukRepository{db}
}

func (r *logProdukRepository) Create(log *entity.LogProduk) error {
	return r.db.Create(log).Error
}

func (r *logProdukRepository) GetByID(id uint) (*entity.LogProduk, error) {
	var log entity.LogProduk
	err := r.db.First(&log, id).Error
	if err != nil {
		return nil, err
	}
	return &log, nil
}
