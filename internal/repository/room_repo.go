package repository

import (
	"database/sql"
	"aduanfp/internal/models"
)

type RoomRepo struct {
	DB *sql.DB
}

func (r *RoomRepo) List() ([]models.Room, error) {
	rows, err := r.DB.Query(`
		SELECT id, code, name, building, floor, category, capacity, status, created_at
		FROM rooms ORDER BY building ASC, code ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []models.Room
	for rows.Next() {
		var rm models.Room
		if err := rows.Scan(&rm.ID, &rm.Code, &rm.Name, &rm.Building, &rm.Floor, &rm.Category, &rm.Capacity, &rm.Status, &rm.CreatedAt); err != nil {
			return nil, err
		}
		rooms = append(rooms, rm)
	}
	if rooms == nil {
		rooms = []models.Room{}
	}
	return rooms, nil
}

func (r *RoomRepo) Create(rm *models.Room) (int64, error) {
	res, err := r.DB.Exec(`
		INSERT INTO rooms (code, name, building, floor, category, capacity, status)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		rm.Code, rm.Name, rm.Building, rm.Floor, rm.Category, rm.Capacity, rm.Status,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *RoomRepo) Update(rm *models.Room) error {
	_, err := r.DB.Exec(`
		UPDATE rooms SET code = ?, name = ?, building = ?, floor = ?, category = ?, capacity = ?, status = ?
		WHERE id = ?`,
		rm.Code, rm.Name, rm.Building, rm.Floor, rm.Category, rm.Capacity, rm.Status, rm.ID,
	)
	return err
}

func (r *RoomRepo) Delete(id int64) error {
	_, err := r.DB.Exec(`DELETE FROM rooms WHERE id = ?`, id)
	return err
}
