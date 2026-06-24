package repository

import (
	"database/sql"
	"go-tutorial/internal/model"
)

type CouponRepository interface {
	GetAllCoupon() ([]model.Coupon, error)
	CreateCoupon(coupon *model.Coupon) error
	GetCouponByID(id string) (model.Coupon, error)
	UpdateCoupon(coupon *model.Coupon) error
	DeleteCoupon(id string) error
}

type couponRepo struct {
	db *sql.DB
}

func NewCouponRepository(db *sql.DB) CouponRepository {
	return &couponRepo{db: db}
}

func (r *couponRepo) GetAllCoupon() ([]model.Coupon, error) {
	query := `SELECT id, code, discount, discount_type, discount_value, active, description, start_date, end_date, used, created_at, created_by, updated_at, updated_by FROM coupon`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var coupons []model.Coupon
	for rows.Next() {
		var coupon model.Coupon
		if err := rows.Scan(&coupon.ID, &coupon.Code, &coupon.Discount, &coupon.Active, &coupon.Description, &coupon.CouponType, &coupon.DiscountType, &coupon.DiscountValue, &coupon.MinOrder, &coupon.MaxDiscount, &coupon.StartDate, &coupon.EndDate, &coupon.Used, &coupon.CreatedAt, &coupon.CreatedBy, &coupon.UpdatedAt, &coupon.UpdatedBy); err != nil {
			return nil, err
		}
		coupons = append(coupons, coupon)
	}
	return coupons, nil
}

func (r *couponRepo) CreateCoupon(coupon *model.Coupon) error {
	query := `INSERT INTO coupon (code, discount, discount_type, discount_value, active, description, start_date, end_date, used, created_at, created_by, updated_at, updated_by) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13) RETURNING id, created_at, updated_at`
	err := r.db.QueryRow(query, coupon.Code, coupon.Discount, coupon.DiscountType, coupon.DiscountValue, coupon.Active, coupon.Description, coupon.StartDate, coupon.EndDate, coupon.Used, coupon.CreatedAt, coupon.CreatedBy, coupon.UpdatedAt, coupon.UpdatedBy).Scan(&coupon.ID, &coupon.CreatedAt, &coupon.UpdatedAt)
	if err != nil {
		return err
	}
	return nil
}

func (r *couponRepo) GetCouponByID(id string) (model.Coupon, error) {
	query := `SELECT * FROM coupon WHERE id = $1`
	var coupon model.Coupon
	err := r.db.QueryRow(query, id).Scan(&coupon.ID, &coupon.Code, &coupon.Discount, &coupon.DiscountType, &coupon.DiscountValue, &coupon.Active, &coupon.Description, &coupon.StartDate, &coupon.EndDate, &coupon.Used, &coupon.CreatedAt, &coupon.CreatedBy, &coupon.UpdatedAt, &coupon.UpdatedBy)
	if err != nil {
		return model.Coupon{}, err
	}
	return coupon, nil
}

func (r *couponRepo) UpdateCoupon(coupon *model.Coupon) error {
	query := `UPDATE coupon SET code = $1, discount = $2, discount_type = $3, discount_value = $4, active = $5, description = $6, start_date = $7, end_date = $8, used = $9, created_at = $10, created_by = $11, updated_at = $12, updated_by = $13 WHERE id = $14`
	err := r.db.QueryRow(query, coupon.Code, coupon.Discount, coupon.DiscountType, coupon.DiscountValue, coupon.Active, coupon.Description, coupon.StartDate, coupon.EndDate, coupon.Used, coupon.CreatedAt, coupon.CreatedBy, coupon.UpdatedAt, coupon.UpdatedBy, coupon.ID).Scan(&coupon.ID, &coupon.CreatedAt, &coupon.UpdatedAt)
	if err != nil {
		return err
	}
	return nil
}

func (r *couponRepo) DeleteCoupon(id string) error {
	query := `DELETE FROM coupon WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&id)
	if err != nil {
		return err
	}
	return nil
}
