package service

import (
	"go-tutorial/internal/model"
	"go-tutorial/internal/repository"
)

type HairstylsService interface {
	GetAllHairStyls() ([]model.HairStyls, error)
	CreateHairStyls(hairstyls *model.HairStyls) error
	UpdateHairStyls(hairstyls *model.HairStyls) error
	DeleteHairStyls(id int) error
}

type hairstylsService struct {
	repo repository.HairstylsRepository
}

func NewHairstylsService(repo repository.HairstylsRepository) HairstylsService {
	return &hairstylsService{repo: repo}
}

func (s *hairstylsService) GetAllHairStyls() ([]model.HairStyls, error) {
	return s.repo.GetAllHairStyls()
}

func (s *hairstylsService) CreateHairStyls(hairstyls *model.HairStyls) error {
	return s.repo.CreateHairStyls(hairstyls)
}

func (s *hairstylsService) UpdateHairStyls(hairstyls *model.HairStyls) error {
	return s.repo.UpdateHairStyls(hairstyls)
}

func (s *hairstylsService) DeleteHairStyls(id int) error {
	return s.repo.DeleteHairStyls(id)
}
