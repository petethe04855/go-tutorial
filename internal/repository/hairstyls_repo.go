package repository

import (
	"database/sql"
	"go-tutorial/internal/model"
)

type HairstylsRepository interface {
	GetAllHairStyls() ([]model.HairStyls, error)
	GetHairStylsByID(id int) (model.HairStyls, error)
	CreateHairStyls(hairstyls *model.HairStyls) error
	UpdateHairStyls(hairstyls *model.HairStyls) error
	DeleteHairStyls(id int) error
}

type hairstylsRepo struct {
	db *sql.DB
}

func NewHairstylsRepository(db *sql.DB) HairstylsRepository {
	return &hairstylsRepo{db: db}
}

func (r *hairstylsRepo) GetAllHairStyls() ([]model.HairStyls, error) {
	query := `SELECT id, name, price, image_url, created_at, updated_at FROM hairstyls`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hairstyls []model.HairStyls
	for rows.Next() {
		var hairstyl model.HairStyls
		if err := rows.Scan(&hairstyl.ID, &hairstyl.Name, &hairstyl.Price, &hairstyl.ImageURL, &hairstyl.CreatedAt, &hairstyl.UpdatedAt); err != nil {
			return nil, err
		}
		hairstyls = append(hairstyls, hairstyl)
	}
	return hairstyls, nil
}

func (r *hairstylsRepo) CreateHairStyls(hairstyls *model.HairStyls) error {

	quick := `INSERT INTO hairstyls (name, price, image_url, time) VALUES ($1, $2, $3, $4) RETURNING id, created_at, updated_at`
	err := r.db.QueryRow(quick, hairstyls.Name, hairstyls.Price, hairstyls.ImageURL, hairstyls.Time).Scan(&hairstyls.ID, &hairstyls.CreatedAt, &hairstyls.UpdatedAt)
	if err != nil {
		return err
	}
	return nil
}

func (r *hairstylsRepo) GetHairStylsByID(id int) (model.HairStyls, error) {
	var hairstyl model.HairStyls
	query := `SELECT id, name, price, image_url, time, created_at, updated_at FROM hairstyls WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&hairstyl.ID, &hairstyl.Name, &hairstyl.Price, &hairstyl.ImageURL, &hairstyl.Time, &hairstyl.CreatedAt, &hairstyl.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.HairStyls{}, sql.ErrNoRows
		}
		return model.HairStyls{}, err
	}
	return hairstyl, nil
}

func (r *hairstylsRepo) UpdateHairStyls(hairstyls *model.HairStyls) error {
	query := `UPDATE hairstyls SET name = $1, price = $2, image_url = $3, time = $4 WHERE id = $5`
	err := r.db.QueryRow(query, hairstyls.Name, hairstyls.Price, hairstyls.ImageURL, hairstyls.Time, hairstyls.ID).Scan(&hairstyls.ID)
	if err != nil {
		return err
	}
	return nil
}

func (r *hairstylsRepo) DeleteHairStyls(id int) error {
	query := `DELETE FROM hairstyls WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&id)
	if err != nil {
		return err
	}
	return nil
}
