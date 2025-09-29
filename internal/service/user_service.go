package service

import (
	"errors"
	"mini_project/internal/entity"
	"mini_project/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	// login & register
	Register(user entity.User) (*entity.User, *entity.Toko, error)
	Login(email, password string) (*entity.User, error)
	Logout(token string) error
	// kelola akun
	GetProfile(id uint) (*entity.User, error)
	UpdateProfile(id uint, input entity.User) (*entity.User, error)
	DeleteAccount(id uint) error
}

type userService struct {
	userRepo repository.UserRepository
	tokoRepo repository.TokoRepository
}

func NewUserService(userRepo repository.UserRepository, tokoRepo repository.TokoRepository) UserService {
	return &userService{userRepo, tokoRepo}
}

// REGISTER
func (s *userService) Register(user entity.User) (*entity.User, *entity.Toko, error) {
	// Hash password
	hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, err
	}
	user.Password = string(hashed)

	// Simpan user
	err = s.userRepo.Create(&user)
	if err != nil {
		return nil, nil, err
	}

	// Buat toko default
	toko := entity.Toko{
		UserID:   user.ID,
		NamaToko: user.Nama + "'s Store",
	}
	err = s.tokoRepo.Create(&toko)
	if err != nil {
		return nil, nil, err
	}

	return &user, &toko, nil
}

// LOGIN
func (s *userService) Login(email, password string) (*entity.User, error) {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return nil, errors.New("user not found")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	return user, nil
}

func (s *userService) Logout(token string) error {
	if token == "" {
		return errors.New("token tidak ditemukan")
	}
	// TODO: blacklist token kalau perlu
	return nil
}

// GET PROFILE
func (s *userService) GetProfile(id uint) (*entity.User, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

// UPDATE PROFILE
func (s *userService) UpdateProfile(id uint, input entity.User) (*entity.User, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// update field tertentu
	user.Nama = input.Nama
	user.NoTelp = input.NoTelp
	user.TanggalLahir = input.TanggalLahir
	user.JenisKelamin = input.JenisKelamin
	user.Tentang = input.Tentang
	user.Pekerjaan = input.Pekerjaan
	user.ProvinsiID = input.ProvinsiID
	user.KotaID = input.KotaID

	err = s.userRepo.Update(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// DELETE ACCOUNT
func (s *userService) DeleteAccount(id uint) error {
	_, err := s.userRepo.FindByID(id)
	if err != nil {
		return errors.New("user not found")
	}

	return s.userRepo.Delete(id)
}
