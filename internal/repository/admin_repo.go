package repository

import (
	"database/sql"
	"go-tutorial/internal/model"
)

type AdminRepository interface {
	GetAllAdmin() ([]model.Admin, error)
	CreateAdmin(Admin *model.Admin) error
	GetProfile(id int) (model.Admin, error)
	UpdateAdmin(Admin *model.Admin) error
	DeleteAdmin(id int) error
}

type adminRepo struct {
	db *sql.DB
}

func NewAdminRepository(db *sql.DB) AdminRepository {
	return &adminRepo{db: db}
}

func (r *adminRepo) GetAllAdmin() ([]model.Admin, error) {
	query := `SELECT id, first_name, last_name, email, password, role, created_at, updated_at FROM admin`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var admins []model.Admin
	for rows.Next() {
		var admin model.Admin
		if err := rows.Scan(&admin.ID, &admin.FirstName, &admin.LastName, &admin.Email, &admin.Password, &admin.Role, &admin.CreatedAt, &admin.UpdatedAt); err != nil {
			return nil, err
		}
		admins = append(admins, admin)
	}
	return admins, nil
}

func (r *adminRepo) CreateAdmin(admin *model.Admin) error {
	query := `INSERT INTO admin (first_name, last_name, email, password, role) VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at, updated_at`
	err := r.db.QueryRow(query, admin.FirstName, admin.LastName, admin.Email, admin.Password, admin.Role).Scan(&admin.ID, &admin.CreatedAt, &admin.UpdatedAt)
	if err != nil {
		return err
	}
	return nil
}

func (r *adminRepo) GetProfile(id int) (model.Admin, error) {
	var admin model.Admin
	query := `SELECT id, first_name, last_name, email, password, role, created_at, updated_at FROM admin WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&admin.ID, &admin.FirstName, &admin.LastName, &admin.Email, &admin.Password, &admin.Role, &admin.CreatedAt, &admin.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Admin{}, sql.ErrNoRows
		}
		return model.Admin{}, err
	}
	return admin, nil
}

func (r *adminRepo) UpdateAdmin(Admin *model.Admin) error {
	query := `UPDATE admin SET first_name = $1, last_name = $2, email = $3, password = $4, role = $5 WHERE id = $6`
	err := r.db.QueryRow(query, Admin.FirstName, Admin.LastName, Admin.Email, Admin.Password, Admin.Role, Admin.ID).Scan(&Admin.ID)
	if err != nil {
		return err
	}
	return nil
}

func (r *adminRepo) DeleteAdmin(id int) error {
	query := `DELETE FROM admin WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&id)
	if err != nil {
		return err
	}
	return nil
}
