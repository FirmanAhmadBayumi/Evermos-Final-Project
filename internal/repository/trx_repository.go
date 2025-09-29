package repository

import (
	"mini_project/internal/entity"

	"gorm.io/gorm"
)

type TransaksiRepository interface {
	Create(trx *entity.Trx) error
	GetByUserID(userID uint) ([]entity.Trx, error)
	GetByID(id uint) (*entity.Trx, error)
}

type transaksiRepository struct {
	db *gorm.DB
}

func NewTransaksiRepository(db *gorm.DB) TransaksiRepository {
	return &transaksiRepository{db}
}

func (r *transaksiRepository) Create(trx *entity.Trx) error {
	return r.db.Create(trx).Error
}

func (r *transaksiRepository) GetByUserID(userID uint) ([]entity.Trx, error) {
	var trxs []entity.Trx
	err := r.db.Preload("Details").Preload("Alamat").Where("user_id = ?", userID).Find(&trxs).Error
	return trxs, err
}

func (r *transaksiRepository) GetByID(id uint) (*entity.Trx, error) {
	var trx entity.Trx
	err := r.db.Preload("Details").Preload("Alamat").First(&trx, id).Error
	if err != nil {
		return nil, err
	}
	return &trx, nil
}
