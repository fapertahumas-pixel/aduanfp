package models

import "time"

type User struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	Email            string    `json:"email"`
	PasswordHash     string    `json:"-"`
	Role             string    `json:"role"`
	NimNip           string    `json:"nim_nip"`
	UnitKerja        string    `json:"unit_kerja"`
	Phone            string    `json:"phone"`
	WhatsApp         string    `json:"whatsapp"`
	EmploymentStatus string    `json:"employment_status"` // CS, P3K, PNS, atau kategori custom
	PhotoURL         string    `json:"photo_url"`
	Specialty        string    `json:"specialty"`
	CreatedAt        time.Time `json:"created_at"`
}

type EmploymentStatus struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Room struct {
	ID        int64     `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Building  string    `json:"building"`
	Floor     string    `json:"floor"`
	Category  string    `json:"category"`
	Capacity  int       `json:"capacity"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type ServiceProvider struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"` // internal | eksternal
	Specialty string    `json:"specialty"`
	Company   string    `json:"company"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

type Complaint struct {
	ID                    int64      `json:"id"`
	TicketCode            string     `json:"ticket_code"`
	Title                 string     `json:"title"`
	Description           string     `json:"description"`
	Category              string     `json:"category"`
	Priority              string     `json:"priority"`
	ReporterID            int64      `json:"reporter_id"`
	ReporterName          string     `json:"reporter_name"`
	ReporterRole          string     `json:"reporter_role"`
	ReporterNimNip        string     `json:"reporter_nim_nip"`
	ReporterPhone         string     `json:"reporter_phone"`
	PhotoURL              string     `json:"photo_url"`
	RoomID                int64      `json:"room_id"`
	RoomCode              string     `json:"room_code"`
	RoomName              string     `json:"room_name"`
	RoomBuilding          string     `json:"room_building"`
	AssignedTo            *int64     `json:"assigned_to"`
	AssignedName          string     `json:"assigned_name"`
	Status                string     `json:"status"`
	HandlingType          string     `json:"handling_type"` // belum_ditentukan | atasi_sendiri | perlu_servis
	ServiceProviderID     *int64     `json:"service_provider_id"`
	ServiceProviderName   string     `json:"service_provider_name"`
	ServiceProviderType   string     `json:"service_provider_type"`
	ServiceTechnicianName string     `json:"service_technician_name"`
	ServiceNotes          string     `json:"service_notes"`
	ServiceCost           float64    `json:"service_cost"`
	NeedsPartReplacement  string     `json:"needs_part_replacement"` // "" | "tidak" | "ya"
	PartReplacementNotes  string     `json:"part_replacement_notes"`
	IsOverdue24h          bool       `json:"is_overdue_24h"`
	HoursOpen             float64    `json:"hours_open"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
	ResolvedAt            *time.Time `json:"resolved_at"`
}

type ComplaintLog struct {
	ID          int64     `json:"id"`
	ComplaintID int64     `json:"complaint_id"`
	ActorID     int64     `json:"actor_id"`
	ActorName   string    `json:"actor_name"`
	ActorRole   string    `json:"actor_role"`
	Action      string    `json:"action"`
	Note        string    `json:"note"`
	CreatedAt   time.Time `json:"created_at"`
}

type DashboardSummary struct {
	TotalComplaints  int     `json:"total_complaints"`
	PendingCount     int     `json:"pending_count"`
	InProgressCount  int     `json:"in_progress_count"`
	NeedServiceCount int     `json:"need_service_count"`
	SelfHandledCount int     `json:"self_handled_count"`
	CompletedCount   int     `json:"completed_count"`
	RejectedCount    int     `json:"rejected_count"`
	CompletionRate   float64 `json:"completion_rate"`
	TotalServiceCost float64 `json:"total_service_cost"`
	TotalRooms       int     `json:"total_rooms"`
	TotalTechnicians int     `json:"total_technicians"`
}

type MonthlyStat struct {
	Month       string `json:"month"`
	Total       int    `json:"total"`
	Completed   int    `json:"completed"`
	SelfHandled int    `json:"self_handled"`
	NeedService int    `json:"need_service"`
}

type LabelCount struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

type TechnicianStat struct {
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	Completed   int     `json:"completed"`
	InProgress  int     `json:"in_progress"`
	TotalCost   float64 `json:"total_cost"`
}

type DashboardResponse struct {
	Summary          DashboardSummary `json:"summary"`
	MonthlyStats     []MonthlyStat    `json:"monthly_stats"`
	ByHandlingType   []LabelCount     `json:"by_handling_type"`
	ByReporterRole   []LabelCount     `json:"by_reporter_role"`
	ByCategory       []LabelCount     `json:"by_category"`
	TopRooms         []LabelCount     `json:"top_rooms"`
	TechnicianStats  []TechnicianStat `json:"technician_stats"`
	RecentComplaints []Complaint      `json:"recent_complaints"`
	OverdueAlerts    []Complaint      `json:"overdue_alerts"`
}
