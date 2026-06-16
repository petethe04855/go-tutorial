package service

import (
	"go-tutorial/internal/model"
	"go-tutorial/internal/repository"
)

type AdminService interface {
	GetAllAdmin() ([]model.Admin, error)
	CreateUser(user *model.Admin) error
	GetProfile(id int) (model.Admin, error)
	UpdateUser(user *model.Admin) error
	DeleteUser(id int) error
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

func (s *adminService) CreateUser(user *model.Admin) error {
	return s.repo.CreateUser(user)
}

func (s *adminService) GetProfile(id int) (model.Admin, error) {
	return s.repo.GetProfile(id)
}

func (s *adminService) UpdateUser(user *model.Admin) error {
	return s.repo.UpdateUser(user)
}

func (s *adminService) DeleteUser(id int) error {
	return s.repo.DeleteUser(id)
}
