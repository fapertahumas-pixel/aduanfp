package repository

import (
	"database/sql"
	"aduanfp/internal/models"
)

type ServiceProviderRepo struct {
	DB *sql.DB
}

func (r *ServiceProviderRepo) List() ([]models.ServiceProvider, error) {
	rows, err := r.DB.Query(`
		SELECT id, name, type, specialty, company, phone, email, active, created_at
		FROM service_providers ORDER BY type ASC, name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.ServiceProvider
	for rows.Next() {
		var sp models.ServiceProvider
		var active int
		if err := rows.Scan(&sp.ID, &sp.Name, &sp.Type, &sp.Specialty, &sp.Company, &sp.Phone, &sp.Email, &active, &sp.CreatedAt); err != nil {
			return nil, err
		}
		sp.Active = active == 1
		list = append(list, sp)
	}
	if list == nil {
		list = []models.ServiceProvider{}
	}
	return list, nil
}

func (r *ServiceProviderRepo) Create(sp *models.ServiceProvider) (int64, error) {
	active := 0
	if sp.Active {
		active = 1
	}
	res, err := r.DB.Exec(`
		INSERT INTO service_providers (name, type, specialty, company, phone, email, active)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		sp.Name, sp.Type, sp.Specialty, sp.Company, sp.Phone, sp.Email, active,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *ServiceProviderRepo) Update(sp *models.ServiceProvider) error {
	active := 0
	if sp.Active {
		active = 1
	}
	_, err := r.DB.Exec(`
		UPDATE service_providers
		SET name = ?, type = ?, specialty = ?, company = ?, phone = ?, email = ?, active = ?
		WHERE id = ?`,
		sp.Name, sp.Type, sp.Specialty, sp.Company, sp.Phone, sp.Email, active, sp.ID,
	)
	return err
}

func (r *ServiceProviderRepo) Delete(id int64) error {
	_, err := r.DB.Exec(`DELETE FROM service_providers WHERE id = ?`, id)
	return err
}
