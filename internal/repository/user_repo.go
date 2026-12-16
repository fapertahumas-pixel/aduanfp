package repository

import (
	"database/sql"
	"aduanfp/internal/models"
)

type UserRepo struct {
	DB *sql.DB
}

func (r *UserRepo) FindByEmail(email string) (*models.User, error) {
	u := &models.User{}
	err := r.DB.QueryRow(`
		SELECT id, name, email, password_hash, role, nim_nip, unit_kerja, phone, specialty, created_at
		FROM users WHERE email = ?`, email,
	).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.NimNip, &u.UnitKerja, &u.Phone, &u.Specialty, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *UserRepo) FindByID(id int64) (*models.User, error) {
	u := &models.User{}
	err := r.DB.QueryRow(`
		SELECT id, name, email, password_hash, role, nim_nip, unit_kerja, phone, specialty, created_at
		FROM users WHERE id = ?`, id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.NimNip, &u.UnitKerja, &u.Phone, &u.Specialty, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *UserRepo) List(roleFilter string) ([]models.User, error) {
	query := `SELECT id, name, email, role, nim_nip, unit_kerja, phone, specialty, created_at FROM users`
	var args []interface{}
	if roleFilter != "" {
		query += ` WHERE role = ?`
		args = append(args, roleFilter)
	}
	query += ` ORDER BY role ASC, name ASC`

	rows, err := r.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.NimNip, &u.UnitKerja, &u.Phone, &u.Specialty, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if users == nil {
		users = []models.User{}
	}
	return users, nil
}

func (r *UserRepo) ListWorkers() ([]models.User, error) {
	rows, err := r.DB.Query(`
		SELECT id, name, email, role, nim_nip, unit_kerja, phone, specialty, created_at
		FROM users
		WHERE role IN ('teknisi', 'koordinator', 'admin')
		ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.NimNip, &u.UnitKerja, &u.Phone, &u.Specialty, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if users == nil {
		users = []models.User{}
	}
	return users, nil
}

func (r *UserRepo) Create(u *models.User) (int64, error) {
	res, err := r.DB.Exec(`
		INSERT INTO users (name, email, password_hash, role, nim_nip, unit_kerja, phone, specialty)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		u.Name, u.Email, u.PasswordHash, u.Role, u.NimNip, u.UnitKerja, u.Phone, u.Specialty,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *UserRepo) UpdateRoleAndInfo(id int64, role, unitKerja, phone, specialty string) error {
	_, err := r.DB.Exec(`
		UPDATE users SET role = ?, unit_kerja = ?, phone = ?, specialty = ? WHERE id = ?`,
		role, unitKerja, phone, specialty, id,
	)
	return err
}

func (r *UserRepo) Delete(id int64) error {
	_, err := r.DB.Exec(`DELETE FROM users WHERE id = ?`, id)
	return err
}
