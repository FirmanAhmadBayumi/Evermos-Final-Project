package service

import (
	"mini_project/internal/entity"
	"mini_project/internal/repository"
)

type TokoService interface {
	CreateToko(toko entity.Toko) (entity.Toko, error)
	GetAllTokos() ([]entity.Toko, error)
	GetTokoByID(id uint) (entity.Toko, error)
	UpdateToko(id uint, input entity.Toko) (entity.Toko, error)
	DeleteToko(id uint) error
}

type tokoService struct {
	tokoRepo repository.TokoRepository
}

func NewTokoService(tokoRepo repository.TokoRepository) TokoService {
	return &tokoService{tokoRepo}
}

func (s *tokoService) CreateToko(toko entity.Toko) (entity.Toko, error) {
	err := s.tokoRepo.Create(&toko)
	return toko, err
}

func (s *tokoService) GetAllTokos() ([]entity.Toko, error) {
	return s.tokoRepo.FindAll()
}

func (s *tokoService) GetTokoByID(id uint) (entity.Toko, error) {
	return s.tokoRepo.FindByID(id)
}

func (s *tokoService) UpdateToko(id uint, input entity.Toko) (entity.Toko, error) {
	toko, err := s.tokoRepo.FindByID(id)
	if err != nil {
		return toko, err
	}
	toko.NamaToko = input.NamaToko
	err = s.tokoRepo.Update(&toko)
	return toko, err
}

func (s *tokoService) DeleteToko(id uint) error {
	return s.tokoRepo.Delete(id)
}