package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"aduanfp/internal/models"
)

type ComplaintRepo struct {
	DB *sql.DB
}

type ComplaintFilter struct {
	Status           string
	ExcludeCompleted bool
	HandlingType     string
	ReporterRole     string
	RoomID           int64
	Priority         string
	Search           string
	ReporterID       int64 // jika > 0, hanya tampilkan aduan milik pelapor ini
	AssignedTo       int64 // jika > 0, filter berdasarkan petugas
}

const complaintSelectBase = `
SELECT
	c.id, c.ticket_code, c.title, c.description, c.category, c.priority,
	COALESCE(c.reporter_id, 0),
	COALESCE(NULLIF(c.public_reporter_name, ''), rep.name, 'Pelapor Publik'),
	c.reporter_role,
	COALESCE(NULLIF(c.public_reporter_nim, ''), rep.nim_nip, ''),
	COALESCE(NULLIF(c.public_reporter_phone, ''), rep.phone, ''),
	COALESCE(c.photo_url, ''),
	c.room_id, COALESCE(rm.code, ''), COALESCE(rm.name, ''), COALESCE(rm.building, ''),
	c.assigned_to, COALESCE(asg.name, ''),
	c.status, c.handling_type,
	c.service_provider_id, COALESCE(sp.name, ''), COALESCE(sp.type, ''),
	c.service_technician_name, c.service_notes, c.service_cost,
	COALESCE(c.needs_part_replacement, ''), COALESCE(c.part_replacement_notes, ''),
	c.created_at, c.updated_at, c.resolved_at
FROM complaints c
LEFT JOIN users rep ON c.reporter_id = rep.id
LEFT JOIN rooms rm ON c.room_id = rm.id
LEFT JOIN users asg ON c.assigned_to = asg.id
LEFT JOIN service_providers sp ON c.service_provider_id = sp.id
`

func scanComplaint(scanner interface{ Scan(...interface{}) error }) (models.Complaint, error) {
	var c models.Complaint
	var assignedTo sql.NullInt64
	var spID sql.NullInt64
	var resolvedAt sql.NullTime

	err := scanner.Scan(
		&c.ID, &c.TicketCode, &c.Title, &c.Description, &c.Category, &c.Priority,
		&c.ReporterID, &c.ReporterName, &c.ReporterRole, &c.ReporterNimNip, &c.ReporterPhone, &c.PhotoURL,
		&c.RoomID, &c.RoomCode, &c.RoomName, &c.RoomBuilding,
		&assignedTo, &c.AssignedName,
		&c.Status, &c.HandlingType,
		&spID, &c.ServiceProviderName, &c.ServiceProviderType,
		&c.ServiceTechnicianName, &c.ServiceNotes, &c.ServiceCost,
		&c.NeedsPartReplacement, &c.PartReplacementNotes,
		&c.CreatedAt, &c.UpdatedAt, &resolvedAt,
	)
	if err != nil {
		return c, err
	}
	if assignedTo.Valid {
		v := assignedTo.Int64
		c.AssignedTo = &v
	}
	if spID.Valid {
		v := spID.Int64
		c.ServiceProviderID = &v
	}
	if resolvedAt.Valid {
		t := resolvedAt.Time
		c.ResolvedAt = &t
	}
	// Hitung SLA 24 jam: belum selesai/ditolak, usia >= 24 jam, dan belum ditangani/tanpa catatan teknisi
	c.HoursOpen = time.Since(c.CreatedAt).Hours()
	if c.HoursOpen < 0 {
		c.HoursOpen = 0
	}
	if c.Status != "selesai" && c.Status != "ditolak" && c.HoursOpen >= 24.0 {
		if c.Status == "menunggu" || strings.TrimSpace(c.ServiceNotes) == "" || strings.TrimSpace(c.NeedsPartReplacement) == "" {
			c.IsOverdue24h = true
		}
	}
	return c, nil
}

func (r *ComplaintRepo) List(f ComplaintFilter) ([]models.Complaint, error) {
	var where []string
	var args []interface{}

	if f.Status != "" {
		where = append(where, "c.status = ?")
		args = append(args, f.Status)
	}
	if f.ExcludeCompleted {
		where = append(where, "c.status != 'selesai'")
	}
	if f.HandlingType != "" {
		where = append(where, "c.handling_type = ?")
		args = append(args, f.HandlingType)
	}
	if f.ReporterRole != "" {
		where = append(where, "c.reporter_role = ?")
		args = append(args, f.ReporterRole)
	}
	if f.RoomID > 0 {
		where = append(where, "c.room_id = ?")
		args = append(args, f.RoomID)
	}
	if f.Priority != "" {
		where = append(where, "c.priority = ?")
		args = append(args, f.Priority)
	}
	if f.ReporterID > 0 {
		where = append(where, "c.reporter_id = ?")
		args = append(args, f.ReporterID)
	}
	if f.AssignedTo > 0 {
		where = append(where, "c.assigned_to = ?")
		args = append(args, f.AssignedTo)
	}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		where = append(where, "(c.ticket_code LIKE ? OR c.title LIKE ? OR c.description LIKE ? OR rm.name LIKE ? OR rep.name LIKE ? OR c.service_technician_name LIKE ?)")
		args = append(args, like, like, like, like, like, like)
	}

	query := complaintSelectBase
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY c.created_at DESC"

	rows, err := r.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Complaint
	for rows.Next() {
		item, err := scanComplaint(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	if list == nil {
		list = []models.Complaint{}
	}
	return list, nil
}

func (r *ComplaintRepo) FindByID(id int64) (*models.Complaint, error) {
	row := r.DB.QueryRow(complaintSelectBase+" WHERE c.id = ?", id)
	item, err := scanComplaint(row)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ComplaintRepo) FindByTicketCode(code string) (*models.Complaint, error) {
	row := r.DB.QueryRow(complaintSelectBase+" WHERE UPPER(c.ticket_code) = UPPER(?)", strings.TrimSpace(code))
	item, err := scanComplaint(row)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ComplaintRepo) GenerateTicketCode() (string, error) {
	year := time.Now().Year()
	var count int
	err := r.DB.QueryRow(`SELECT COUNT(*) FROM complaints`).Scan(&count)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("ADU-%d-%03d", year, count+1), nil
}

func (r *ComplaintRepo) Create(c *models.Complaint, actorID int64) (int64, error) {
	now := time.Now()
	var repID interface{}
	var actID interface{}
	actorLabel := ""
	if c.ReporterID > 0 {
		repID = c.ReporterID
		actID = actorID
	} else {
		repID = nil
		actID = nil
		actorLabel = c.ReporterName + " (Publik)"
	}

	res, err := r.DB.Exec(`
		INSERT INTO complaints (
			ticket_code, title, description, category, priority,
			reporter_id, reporter_role, public_reporter_name, public_reporter_nim, public_reporter_phone,
			photo_url, room_id, status, handling_type,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'menunggu', 'belum_ditentukan', ?, ?)`,
		c.TicketCode, c.Title, c.Description, c.Category, c.Priority,
		repID, c.ReporterRole, c.ReporterName, c.ReporterNimNip, c.ReporterPhone,
		c.PhotoURL, c.RoomID, now, now,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	_, _ = r.DB.Exec(`
		INSERT INTO complaint_logs (complaint_id, actor_id, actor_label, action, note, created_at)
		VALUES (?, ?, ?, 'Aduan Dibuat', ?, ?)`,
		id, actID, actorLabel, fmt.Sprintf("Tiket %s dibuat (%s)", c.TicketCode, c.Category), now,
	)
	return id, nil
}

type UpdateHandlingInput struct {
	Status                string
	HandlingType          string
	AssignedTo            *int64
	ServiceProviderID     *int64
	ServiceTechnicianName string
	ServiceNotes          string
	ServiceCost           float64
	NeedsPartReplacement  string
	PartReplacementNotes  string
	Priority              string
	LogNote               string
}

func (r *ComplaintRepo) UpdateHandling(id int64, in UpdateHandlingInput, actorID int64) error {
	now := time.Now()
	var resolvedAt interface{}
	if in.Status == "selesai" {
		resolvedAt = now
	} else {
		resolvedAt = nil
	}

	_, err := r.DB.Exec(`
		UPDATE complaints
		SET status = ?,
			handling_type = ?,
			assigned_to = ?,
			service_provider_id = ?,
			service_technician_name = ?,
			service_notes = ?,
			service_cost = ?,
			needs_part_replacement = ?,
			part_replacement_notes = ?,
			priority = ?,
			updated_at = ?,
			resolved_at = CASE WHEN ? = 'selesai' THEN COALESCE(resolved_at, ?) ELSE NULL END
		WHERE id = ?`,
		in.Status, in.HandlingType, in.AssignedTo, in.ServiceProviderID,
		in.ServiceTechnicianName, in.ServiceNotes, in.ServiceCost,
		in.NeedsPartReplacement, in.PartReplacementNotes, in.Priority,
		now, in.Status, resolvedAt, id,
	)
	if err != nil {
		return err
	}

	partInfo := "Tidak ganti part"
	if in.NeedsPartReplacement == "ya" {
		partInfo = "Perlu ganti part: " + in.PartReplacementNotes
	}
	action := fmt.Sprintf("Status: %s | Penanganan: %s | %s", in.Status, in.HandlingType, partInfo)
	note := in.LogNote
	if note == "" {
		note = in.ServiceNotes
	}
	_, _ = r.DB.Exec(`
		INSERT INTO complaint_logs (complaint_id, actor_id, action, note, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		id, actorID, action, note, now,
	)
	return nil
}

func (r *ComplaintRepo) Delete(id int64) error {
	_, err := r.DB.Exec(`DELETE FROM complaints WHERE id = ?`, id)
	return err
}

func (r *ComplaintRepo) GetLogs(complaintID int64) ([]models.ComplaintLog, error) {
	rows, err := r.DB.Query(`
		SELECT l.id, l.complaint_id, COALESCE(l.actor_id, 0),
			COALESCE(NULLIF(l.actor_label, ''), u.name, 'Pelapor Publik'),
			COALESCE(u.role, 'publik'), l.action, l.note, l.created_at
		FROM complaint_logs l
		LEFT JOIN users u ON l.actor_id = u.id
		WHERE l.complaint_id = ?
		ORDER BY l.created_at DESC`, complaintID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.ComplaintLog
	for rows.Next() {
		var item models.ComplaintLog
		if err := rows.Scan(&item.ID, &item.ComplaintID, &item.ActorID, &item.ActorName, &item.ActorRole, &item.Action, &item.Note, &item.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, item)
	}
	if logs == nil {
		logs = []models.ComplaintLog{}
	}
	return logs, nil
}

// GetDashboard mengambil seluruh ringkasan KPI & data grafik langsung dari SQL.
func (r *ComplaintRepo) GetDashboard(reporterID int64) (*models.DashboardResponse, error) {
	resp := &models.DashboardResponse{}
	whereClause := ""
	var args []interface{}
	if reporterID > 0 {
		whereClause = " WHERE reporter_id = ?"
		args = append(args, reporterID)
	}

	// 1. Summary KPI
	var sum models.DashboardSummary
	err := r.DB.QueryRow(`
		SELECT
			COUNT(*) AS total,
			COALESCE(SUM(CASE WHEN status IN ('menunggu', 'ditinjau') THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'diproses' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN handling_type = 'perlu_servis' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN handling_type = 'atasi_sendiri' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'selesai' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'ditolak' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(service_cost), 0)
		FROM complaints`+whereClause, args...,
	).Scan(
		&sum.TotalComplaints, &sum.PendingCount, &sum.InProgressCount,
		&sum.NeedServiceCount, &sum.SelfHandledCount, &sum.CompletedCount,
		&sum.RejectedCount, &sum.TotalServiceCost,
	)
	if err != nil {
		return nil, err
	}
	if sum.TotalComplaints > 0 {
		sum.CompletionRate = float64(sum.CompletedCount) * 100.0 / float64(sum.TotalComplaints)
	}
	_ = r.DB.QueryRow(`SELECT COUNT(*) FROM rooms`).Scan(&sum.TotalRooms)
	_ = r.DB.QueryRow(`SELECT COUNT(*) FROM service_providers WHERE active = 1`).Scan(&sum.TotalTechnicians)
	resp.Summary = sum

	// 2. Monthly Stats (Tren aduan masuk vs pekerjaan selesai per bulan)
	mRows, err := r.DB.Query(`
		SELECT
			COALESCE(substr(CAST(created_at AS TEXT), 1, 7), 'Unknown') AS ym,
			COUNT(*) AS total,
			COALESCE(SUM(CASE WHEN status = 'selesai' THEN 1 ELSE 0 END), 0) AS completed,
			COALESCE(SUM(CASE WHEN status = 'selesai' AND handling_type = 'atasi_sendiri' THEN 1 ELSE 0 END), 0) AS self_handled,
			COALESCE(SUM(CASE WHEN status = 'selesai' AND handling_type = 'perlu_servis' THEN 1 ELSE 0 END), 0) AS need_service
		FROM complaints`+whereClause+`
		GROUP BY ym
		ORDER BY ym ASC
		LIMIT 12`, args...,
	)
	if err != nil {
		return nil, err
	}
	defer mRows.Close()
	for mRows.Next() {
		var ms models.MonthlyStat
		if err := mRows.Scan(&ms.Month, &ms.Total, &ms.Completed, &ms.SelfHandled, &ms.NeedService); err == nil {
			resp.MonthlyStats = append(resp.MonthlyStats, ms)
		}
	}
	if resp.MonthlyStats == nil {
		resp.MonthlyStats = []models.MonthlyStat{}
	}

	// 3. By Handling Type
	hRows, err := r.DB.Query(`
		SELECT handling_type, COUNT(*) FROM complaints`+whereClause+` GROUP BY handling_type`, args...,
	)
	if err == nil {
		defer hRows.Close()
		for hRows.Next() {
			var lc models.LabelCount
			if err := hRows.Scan(&lc.Label, &lc.Count); err == nil {
				resp.ByHandlingType = append(resp.ByHandlingType, lc)
			}
		}
	}
	if resp.ByHandlingType == nil {
		resp.ByHandlingType = []models.LabelCount{}
	}

	// 4. By Reporter Role
	rRows, err := r.DB.Query(`
		SELECT reporter_role, COUNT(*) FROM complaints`+whereClause+` GROUP BY reporter_role ORDER BY COUNT(*) DESC`, args...,
	)
	if err == nil {
		defer rRows.Close()
		for rRows.Next() {
			var lc models.LabelCount
			if err := rRows.Scan(&lc.Label, &lc.Count); err == nil {
				resp.ByReporterRole = append(resp.ByReporterRole, lc)
			}
		}
	}
	if resp.ByReporterRole == nil {
		resp.ByReporterRole = []models.LabelCount{}
	}

	// 5. By Category
	cRows, err := r.DB.Query(`
		SELECT category, COUNT(*) FROM complaints`+whereClause+` GROUP BY category ORDER BY COUNT(*) DESC`, args...,
	)
	if err == nil {
		defer cRows.Close()
		for cRows.Next() {
			var lc models.LabelCount
			if err := cRows.Scan(&lc.Label, &lc.Count); err == nil {
				resp.ByCategory = append(resp.ByCategory, lc)
			}
		}
	}
	if resp.ByCategory == nil {
		resp.ByCategory = []models.LabelCount{}
	}

	// 6. Top Rooms
	roomRows, err := r.DB.Query(`
		SELECT COALESCE(rm.code || ' - ' || rm.name, 'Tidak Diketahui'), COUNT(*)
		FROM complaints c
		LEFT JOIN rooms rm ON c.room_id = rm.id`+strings.ReplaceAll(whereClause, "reporter_id", "c.reporter_id")+`
		GROUP BY c.room_id
		ORDER BY COUNT(*) DESC
		LIMIT 6`, args...,
	)
	if err == nil {
		defer roomRows.Close()
		for roomRows.Next() {
			var lc models.LabelCount
			if err := roomRows.Scan(&lc.Label, &lc.Count); err == nil {
				resp.TopRooms = append(resp.TopRooms, lc)
			}
		}
	}
	if resp.TopRooms == nil {
		resp.TopRooms = []models.LabelCount{}
	}

	// 7. Technician / Service Provider Completed Work Stats
	tRows, err := r.DB.Query(`
		SELECT
			COALESCE(NULLIF(c.service_technician_name, ''), sp.name, asg.name, 'Belum Ditugaskan') AS tech_name,
			COALESCE(sp.type, 'internal') AS sp_type,
			COALESCE(SUM(CASE WHEN c.status = 'selesai' THEN 1 ELSE 0 END), 0) AS completed,
			COALESCE(SUM(CASE WHEN c.status IN ('diproses', 'perlu_servis', 'ditinjau') THEN 1 ELSE 0 END), 0) AS in_progress,
			COALESCE(SUM(c.service_cost), 0) AS total_cost
		FROM complaints c
		LEFT JOIN service_providers sp ON c.service_provider_id = sp.id
		LEFT JOIN users asg ON c.assigned_to = asg.id`+strings.ReplaceAll(whereClause, "reporter_id", "c.reporter_id")+`
		WHERE c.service_technician_name != '' OR c.service_provider_id IS NOT NULL OR c.assigned_to IS NOT NULL
		GROUP BY tech_name, sp_type
		ORDER BY completed DESC, in_progress DESC
		LIMIT 8`, args...,
	)
	if err == nil {
		defer tRows.Close()
		for tRows.Next() {
			var ts models.TechnicianStat
			if err := tRows.Scan(&ts.Name, &ts.Type, &ts.Completed, &ts.InProgress, &ts.TotalCost); err == nil {
				resp.TechnicianStats = append(resp.TechnicianStats, ts)
			}
		}
	}
	if resp.TechnicianStats == nil {
		resp.TechnicianStats = []models.TechnicianStat{}
	}

	// 8. Recent 6 Complaints & Overdue >24h Alerts
	allList, err := r.List(ComplaintFilter{ReporterID: reporterID})
	if err == nil {
		var overdue []models.Complaint
		for _, item := range allList {
			if item.IsOverdue24h {
				overdue = append(overdue, item)
			}
		}
		if overdue == nil {
			overdue = []models.Complaint{}
		}
		resp.OverdueAlerts = overdue

		if len(allList) > 6 {
			resp.RecentComplaints = allList[:6]
		} else {
			resp.RecentComplaints = allList
		}
	} else {
		resp.RecentComplaints = []models.Complaint{}
		resp.OverdueAlerts = []models.Complaint{}
	}

	return resp, nil
}
