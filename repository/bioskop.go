package repository

import (
	"database/sql"
	"golang-gin/config"
	"golang-gin/model"
)

// Perbaikan: Mengubah RETURNING * menjadi RETURNING id
func CreateBioskop(bioskop *model.Bioskop) error {
	query := `
		INSERT INTO bioskop (nama, lokasi, rating)
		VALUES ($1, $2, $3)
		RETURNING id
	`
	err := config.DB.QueryRow(query, bioskop.Nama, bioskop.Lokasi, bioskop.Rating).Scan(&bioskop.ID)
	return err
}

func GetAllBioskop() ([]model.Bioskop, error) {
	query := `SELECT id, nama, lokasi, rating FROM bioskop`
	rows, err := config.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var listBioskop []model.Bioskop
	for rows.Next() {
		var b model.Bioskop
		if err := rows.Scan(&b.ID, &b.Nama, &b.Lokasi, &b.Rating); err != nil {
			return nil, err
		}
		listBioskop = append(listBioskop, b)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return listBioskop, nil
}

func GetBioskopByID(id int) (*model.Bioskop, error) {
	query := `SELECT id, nama, lokasi, rating FROM bioskop WHERE id = $1`
	var b model.Bioskop
	err := config.DB.QueryRow(query, id).Scan(&b.ID, &b.Nama, &b.Lokasi, &b.Rating)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Data tidak ditemukan
		}
		return nil, err
	}
	return &b, nil
}

func UpdateBioskop(id int, bioskop *model.Bioskop) (bool, error) {
	query := `
		UPDATE bioskop 
		SET nama = $1, lokasi = $2, rating = $3 
		WHERE id = $4
	`
	result, err := config.DB.Exec(query, bioskop.Nama, bioskop.Lokasi, bioskop.Rating, id)
	if err != nil {
		return false, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil
}

func DeleteBioskop(id int) (bool, error) {
	query := `DELETE FROM bioskop WHERE id = $1`
	result, err := config.DB.Exec(query, id)
	if err != nil {
		return false, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil
}
