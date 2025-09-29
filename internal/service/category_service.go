package service

import (
	"errors"
	"mini_project/internal/entity"
	"mini_project/internal/repository"
)

type KategoriService interface {
	CreateKategori(isAdmin bool, kategori entity.Category) (*entity.Category, error)
	GetAllKategori() ([]entity.Category, error)
	UpdateKategori(isAdmin bool, id uint, kategori entity.Category) (*entity.Category, error)
	DeleteKategori(isAdmin bool, id uint) error
}

type kategoriService struct {
	repo repository.KategoriRepository
}

func NewKategoriService(repo repository.KategoriRepository) KategoriService {
	return &kategoriService{repo}
}

func (s *kategoriService) CreateKategori(isAdmin bool, kategori entity.Category) (*entity.Category, error) {
	if !isAdmin {
		return nil, errors.New("hanya admin yang bisa membuat kategori")
	}
	err := s.repo.Create(&kategori)
	if err != nil {
		return nil, err
	}
	return &kategori, nil
}

func (s *kategoriService) GetAllKategori() ([]entity.Category, error) {
	return s.repo.GetAll()
}

func (s *kategoriService) UpdateKategori(isAdmin bool, id uint, kategori entity.Category) (*entity.Category, error) {
	if !isAdmin {
		return nil, errors.New("hanya admin yang bisa update kategori")
	}

	existing, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	existing.Nama = kategori.Nama
	err = s.repo.Update(existing)
	if err != nil {
		return nil, err
	}

	return existing, nil
}

func (s *kategoriService) DeleteKategori(isAdmin bool, id uint) error {
	if !isAdmin {
		return errors.New("hanya admin yang bisa delete kategori")
	}
	return s.repo.Delete(id)
}
