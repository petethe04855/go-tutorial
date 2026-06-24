package service

import (
	"go-tutorial/internal/model"
	"go-tutorial/internal/repository"
)

type CouponService interface {
	GetAllCoupon() ([]model.Coupon, error)
	CreateCoupon(coupon *model.Coupon) error
	GetCouponByID(id string) (model.Coupon, error)
	UpdateCoupon(coupon *model.Coupon) error
	DeleteCoupon(id string) error
}

type couponService struct {
	repo repository.CouponRepository
}

func NewCouponService(repo repository.CouponRepository) CouponService {
	return &couponService{repo: repo}
}

func (s *couponService) GetAllCoupon() ([]model.Coupon, error) {
	return s.repo.GetAllCoupon()
}

func (s *couponService) CreateCoupon(coupon *model.Coupon) error {
	return s.repo.CreateCoupon(coupon)
}

func (s *couponService) GetCouponByID(id string) (model.Coupon, error) {
	return s.repo.GetCouponByID(id)
}

func (s *couponService) UpdateCoupon(coupon *model.Coupon) error {
	return s.repo.UpdateCoupon(coupon)
}

func (s *couponService) DeleteCoupon(id string) error {
	return s.repo.DeleteCoupon(id)
}
