package service

import (
	"errors"
	"mini_project/internal/entity"
	"mini_project/internal/repository"
)

type AlamatService interface {
	Create(userID uint, input entity.Alamat) (entity.Alamat, error)
	GetByUser(userID uint, page, pageSize int) ([]entity.Alamat, int64, error)
	Update(userID uint, id uint, input entity.Alamat) (entity.Alamat, error)
	Delete(userID uint, id uint) error
}

type alamatService struct {
	repo repository.AlamatRepository
}

func NewAlamatService(repo repository.AlamatRepository) AlamatService {
	return &alamatService{repo}
}

func (s *alamatService) Create(userID uint, input entity.Alamat) (entity.Alamat, error) {
	input.UserID = userID
	return s.repo.Create(input)
}

func (s *alamatService) GetByUser(userID uint, page, pageSize int) ([]entity.Alamat, int64, error) {
	offset := (page - 1) * pageSize
	return s.repo.GetByUser(userID, pageSize, offset)
}

func (s *alamatService) Update(userID uint, id uint, input entity.Alamat) (entity.Alamat, error) {
	alamat, err := s.repo.GetByID(id)
	if err != nil {
		return alamat, err
	}
	if alamat.UserID != userID {
		return alamat, errors.New("tidak boleh update alamat user lain")
	}
	alamat.JudulAlamat = input.JudulAlamat
	alamat.NamaPenerima= input.NamaPenerima
	alamat.NoTelp = input.NoTelp
	alamat.DetailAlamat = input.DetailAlamat

	return s.repo.Update(alamat)
}

func (s *alamatService) Delete(userID uint, id uint) error {
	alamat, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if alamat.UserID != userID {
		return errors.New("tidak boleh hapus alamat user lain")
	}
	return s.repo.Delete(id)
}
