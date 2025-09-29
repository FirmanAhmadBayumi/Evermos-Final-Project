package repository

import (
	"mini_project/internal/entity"

	"gorm.io/gorm"
)

type DetailTrxRepository interface {
	Create(detail *entity.DetailTrx) error
	GetByTrxID(trxID uint) ([]entity.DetailTrx, error)
}

type detailTrxRepository struct {
	db *gorm.DB
}

func NewDetailTrxRepository(db *gorm.DB) DetailTrxRepository {
	return &detailTrxRepository{db}
}

func (r *detailTrxRepository) Create(detail *entity.DetailTrx) error {
	return r.db.Create(detail).Error
}

func (r *detailTrxRepository) GetByTrxID(trxID uint) ([]entity.DetailTrx, error) {
	var details []entity.DetailTrx
	err := r.db.Preload("LogProduk").Preload("Toko").Where("trx_id = ?", trxID).Find(&details).Error
	return details, err
}
