package service

import (
	"go-tutorial/internal/model"
	"go-tutorial/internal/repository"
)

type AdminService interface {
	GetAllAdmin() ([]model.Admin, error)
	CreateAdmin(admin *model.Admin) error
	GetProfile(id int) (model.Admin, error)
	UpdateAdmin(admin *model.Admin) error
	DeleteAdmin(id int) error
}

type adminService struct {
	repo repository.AdminRepository
}

func NewAdminService(repo repository.AdminRepository) AdminService {
	return &adminService{repo: repo}
}

func (s *adminService) GetAllAdmin() ([]model.Admin, error) {
	return s.repo.GetAllAdmin()
}

func (s *adminService) CreateAdmin(admin *model.Admin) error {
	return s.repo.CreateAdmin(admin)
}

func (s *adminService) GetProfile(id int) (model.Admin, error) {
	return s.repo.GetProfile(id)
}

func (s *adminService) UpdateAdmin(admin *model.Admin) error {
	return s.repo.UpdateAdmin(admin)
}

func (s *adminService) DeleteAdmin(id int) error {
	return s.repo.DeleteAdmin(id)
}
