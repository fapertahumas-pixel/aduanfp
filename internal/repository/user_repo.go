package repository

import (
	"database/sql"
	"aduanfp/internal/models"
)

type UserRepo struct {
	DB *sql.DB
}

const userSelectCols = `id, name, email, password_hash, role, nim_nip, unit_kerja, phone, COALESCE(whatsapp, ''), COALESCE(employment_status, ''), COALESCE(photo_url, ''), specialty, created_at`

func (r *UserRepo) FindByEmail(email string) (*models.User, error) {
	u := &models.User{}
	err := r.DB.QueryRow(`SELECT `+userSelectCols+` FROM users WHERE email = ?`, email).Scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.NimNip, &u.UnitKerja, &u.Phone,
		&u.WhatsApp, &u.EmploymentStatus, &u.PhotoURL, &u.Specialty, &u.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *UserRepo) FindByID(id int64) (*models.User, error) {
	u := &models.User{}
	err := r.DB.QueryRow(`SELECT `+userSelectCols+` FROM users WHERE id = ?`, id).Scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.NimNip, &u.UnitKerja, &u.Phone,
		&u.WhatsApp, &u.EmploymentStatus, &u.PhotoURL, &u.Specialty, &u.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *UserRepo) List(roleFilter string) ([]models.User, error) {
	query := `SELECT id, name, email, role, nim_nip, unit_kerja, phone, COALESCE(whatsapp, ''), COALESCE(employment_status, ''), COALESCE(photo_url, ''), specialty, created_at FROM users`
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
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.NimNip, &u.UnitKerja, &u.Phone, &u.WhatsApp, &u.EmploymentStatus, &u.PhotoURL, &u.Specialty, &u.CreatedAt); err != nil {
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
		SELECT id, name, email, role, nim_nip, unit_kerja, phone, COALESCE(whatsapp, ''), COALESCE(employment_status, ''), COALESCE(photo_url, ''), specialty, created_at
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
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.NimNip, &u.UnitKerja, &u.Phone, &u.WhatsApp, &u.EmploymentStatus, &u.PhotoURL, &u.Specialty, &u.CreatedAt); err != nil {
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
		INSERT INTO users (name, email, password_hash, role, nim_nip, unit_kerja, phone, whatsapp, employment_status, photo_url, specialty)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.Name, u.Email, u.PasswordHash, u.Role, u.NimNip, u.UnitKerja, u.Phone, u.WhatsApp, u.EmploymentStatus, u.PhotoURL, u.Specialty,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *UserRepo) UpdateFull(u *models.User, updatePassword bool) error {
	if updatePassword && u.PasswordHash != "" {
		_, err := r.DB.Exec(`
			UPDATE users
			SET name = ?, email = ?, password_hash = ?, role = ?, nim_nip = ?, unit_kerja = ?,
				phone = ?, whatsapp = ?, employment_status = ?, photo_url = ?, specialty = ?
			WHERE id = ?`,
			u.Name, u.Email, u.PasswordHash, u.Role, u.NimNip, u.UnitKerja,
			u.Phone, u.WhatsApp, u.EmploymentStatus, u.PhotoURL, u.Specialty, u.ID,
		)
		return err
	}
	_, err := r.DB.Exec(`
		UPDATE users
		SET name = ?, email = ?, role = ?, nim_nip = ?, unit_kerja = ?,
			phone = ?, whatsapp = ?, employment_status = ?, photo_url = ?, specialty = ?
		WHERE id = ?`,
		u.Name, u.Email, u.Role, u.NimNip, u.UnitKerja,
		u.Phone, u.WhatsApp, u.EmploymentStatus, u.PhotoURL, u.Specialty, u.ID,
	)
	return err
}

func (r *UserRepo) Delete(id int64) error {
	// Lepaskan referensi opsional sebelum hapus agar riwayat aduan tetap aman
	var name string
	_ = r.DB.QueryRow(`SELECT name FROM users WHERE id = ?`, id).Scan(&name)
	_, _ = r.DB.Exec(`UPDATE complaints SET assigned_to = NULL WHERE assigned_to = ?`, id)
	_, _ = r.DB.Exec(`UPDATE complaints SET public_reporter_name = CASE WHEN public_reporter_name = '' THEN ? ELSE public_reporter_name END, reporter_id = NULL WHERE reporter_id = ?`, name, id)
	_, _ = r.DB.Exec(`UPDATE complaint_logs SET actor_label = CASE WHEN actor_label = '' THEN ? ELSE actor_label END, actor_id = NULL WHERE actor_id = ?`, name, id)
	_, err := r.DB.Exec(`DELETE FROM users WHERE id = ?`, id)
	return err
}

// --- EMPLOYMENT STATUSES (CS, P3K, PNS, dll.) ---

func (r *UserRepo) ListEmploymentStatuses() ([]models.EmploymentStatus, error) {
	rows, err := r.DB.Query(`SELECT id, name, created_at FROM employment_statuses ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.EmploymentStatus
	for rows.Next() {
		var es models.EmploymentStatus
		if err := rows.Scan(&es.ID, &es.Name, &es.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, es)
	}
	if list == nil {
		list = []models.EmploymentStatus{}
	}
	return list, nil
}

func (r *UserRepo) CreateEmploymentStatus(name string) (int64, error) {
	res, err := r.DB.Exec(`INSERT INTO employment_statuses (name) VALUES (?)`, name)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *UserRepo) DeleteEmploymentStatus(id int64) error {
	_, err := r.DB.Exec(`DELETE FROM employment_statuses WHERE id = ?`, id)
	return err
}
