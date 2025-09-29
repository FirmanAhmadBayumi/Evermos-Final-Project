package service

import (
	"errors"
	"fmt"
	"mini_project/internal/entity"
	"mini_project/internal/repository"
	"time"
)

type TransaksiService interface {
	CreateTransaksi(userID uint, alamatID uint, methodBayar string, items []entity.DetailTrx) (*entity.Trx, error)
	GetTransaksiByUser(userID uint) ([]entity.Trx, error)
	GetDetailTransaksi(trxID uint) (*entity.Trx, error)
}

type transaksiService struct {
	trxRepo       repository.TransaksiRepository
	detailTrxRepo repository.DetailTrxRepository
	logProdukRepo repository.LogProdukRepository
}

func NewTransaksiService(
	trxRepo repository.TransaksiRepository,
	detailTrxRepo repository.DetailTrxRepository,
	logProdukRepo repository.LogProdukRepository,
) TransaksiService {
	return &transaksiService{trxRepo, detailTrxRepo, logProdukRepo}
}

func (s *transaksiService) CreateTransaksi(userID uint, alamatID uint, methodBayar string, items []entity.DetailTrx) (*entity.Trx, error) {
	if len(items) == 0 {
		return nil, errors.New("item transaksi tidak boleh kosong")
	}

	var total int
	for _, item := range items {
		total += item.HargaTotal
	}

	trx := entity.Trx{
		UserID:           userID,
		AlamatPengiriman: alamatID,
		HargaTotal:       total,
		MethodBayar:      methodBayar,
		KodeInvoice:      fmt.Sprintf("INV-%d-%d", userID, time.Now().Unix()),
	}

	err := s.trxRepo.Create(&trx)
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		item.TrxID = trx.ID
		err := s.detailTrxRepo.Create(&item)
		if err != nil {
			return nil, err
		}
	}

	return &trx, nil
}

func (s *transaksiService) GetTransaksiByUser(userID uint) ([]entity.Trx, error) {
	return s.trxRepo.GetByUserID(userID)
}

func (s *transaksiService) GetDetailTransaksi(trxID uint) (*entity.Trx, error) {
	return s.trxRepo.GetByID(trxID)
}
