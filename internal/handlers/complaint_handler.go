package handlers

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"aduanfp/internal/auth"
	"aduanfp/internal/models"
	"aduanfp/internal/realtime"
	"aduanfp/internal/repository"
	"github.com/gin-gonic/gin"
)

type ComplaintHandler struct {
	Complaints *repository.ComplaintRepo
	Broker     *realtime.Broker
}

type createComplaintReq struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
	Category    string `json:"category" binding:"required"`
	Priority    string `json:"priority"`
	RoomID      int64  `json:"room_id" binding:"required"`
}

type updateHandlingReq struct {
	Status                string  `json:"status" binding:"required"`
	HandlingType          string  `json:"handling_type" binding:"required"`
	AssignedTo            *int64  `json:"assigned_to"`
	ServiceProviderID     *int64  `json:"service_provider_id"`
	ServiceTechnicianName string  `json:"service_technician_name"`
	ServiceNotes          string  `json:"service_notes"`
	ServiceCost           float64 `json:"service_cost"`
	NeedsPartReplacement  string  `json:"needs_part_replacement"` // "ya" | "tidak"
	PartReplacementNotes  string  `json:"part_replacement_notes"`
	Priority              string  `json:"priority"`
	LogNote               string  `json:"log_note"`
}

func (h *ComplaintHandler) List(c *gin.Context) {
	role := c.GetString("user_role")
	uid := c.GetInt64("user_id")

	roomID, _ := strconv.ParseInt(c.Query("room_id"), 10, 64)
	filter := repository.ComplaintFilter{
		Status:           c.Query("status"),
		ExcludeCompleted: c.Query("exclude_completed") == "1",
		HandlingType:     c.Query("handling_type"),
		ReporterRole:     c.Query("reporter_role"),
		RoomID:           roomID,
		Priority:         c.Query("priority"),
		Search:           strings.TrimSpace(c.Query("q")),
	}

	if c.Query("mine") == "1" || (!auth.IsStaffRole(role) && c.Query("all") != "1") {
		filter.ReporterID = uid
	}
	if c.Query("assigned_me") == "1" {
		filter.AssignedTo = uid
	}

	list, err := h.Complaints.List(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat daftar aduan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func (h *ComplaintHandler) Detail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}
	item, err := h.Complaints.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Aduan tidak ditemukan"})
		return
	}
	logs, _ := h.Complaints.GetLogs(id)
	c.JSON(http.StatusOK, gin.H{"data": item, "logs": logs})
}

func (h *ComplaintHandler) Create(c *gin.Context) {
	var title, description, category, priority, photoURL string
	var roomID int64

	contentType := c.GetHeader("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		title = strings.TrimSpace(c.PostForm("title"))
		description = strings.TrimSpace(c.PostForm("description"))
		category = strings.TrimSpace(c.PostForm("category"))
		priority = strings.TrimSpace(c.PostForm("priority"))
		roomID, _ = strconv.ParseInt(c.PostForm("room_id"), 10, 64)
		var err error
		photoURL, err = SaveUploadedImage(c, "photo")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if title == "" || description == "" || category == "" || roomID <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Judul, deskripsi, kategori, dan ruangan wajib diisi"})
			return
		}
	} else {
		var req createComplaintReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Judul, deskripsi, kategori, dan ruangan wajib diisi"})
			return
		}
		title = strings.TrimSpace(req.Title)
		description = strings.TrimSpace(req.Description)
		category = req.Category
		priority = req.Priority
		roomID = req.RoomID
	}

	if priority == "" {
		priority = "sedang"
	}

	ticketCode, err := h.Complaints.GenerateTicketCode()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat nomor tiket"})
		return
	}

	uid := c.GetInt64("user_id")
	role := c.GetString("user_role")

	item := &models.Complaint{
		TicketCode:   ticketCode,
		Title:        title,
		Description:  description,
		Category:     category,
		Priority:     priority,
		ReporterID:   uid,
		ReporterRole: role,
		PhotoURL:     photoURL,
		RoomID:       roomID,
	}

	id, err := h.Complaints.Create(item, uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan aduan: " + err.Error()})
		return
	}
	created, _ := h.Complaints.FindByID(id)
	if created != nil && h.Broker != nil {
		h.Broker.Broadcast(realtime.NotificationEvent{
			ID:           created.ID,
			TicketCode:   created.TicketCode,
			Title:        created.Title,
			Category:     created.Category,
			Priority:     created.Priority,
			ReporterName: created.ReporterName,
			ReporterRole: created.ReporterRole,
			RoomName:     created.RoomCode + " - " + created.RoomName,
			PhotoURL:     created.PhotoURL,
			Source:       "portal",
			CreatedAt:    created.CreatedAt,
		})
	}
	c.JSON(http.StatusCreated, gin.H{"data": created, "message": "Aduan berhasil dikirim dengan kode " + ticketCode})
}

func (h *ComplaintHandler) UpdateHandling(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}

	var req updateHandlingReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Status dan tipe penanganan wajib diisi"})
		return
	}

	existing, err := h.Complaints.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Aduan tidak ditemukan"})
		return
	}

	// Wajib isi tanda penggantian part & catatan teknisi sebelum mengganti status
	needsPart := strings.TrimSpace(req.NeedsPartReplacement)
	partNotes := strings.TrimSpace(req.PartReplacementNotes)
	serviceNotes := strings.TrimSpace(req.ServiceNotes)

	if req.Status != "menunggu" {
		if needsPart != "ya" && needsPart != "tidak" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Wajib menandai terlebih dahulu apakah ada part yang perlu diganti (Ya / Tidak) sebelum mengganti status"})
			return
		}
		if needsPart == "ya" && partNotes == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Wajib mengisi rincian part yang perlu diganti"})
			return
		}
		if serviceNotes == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Wajib mengisi catatan pengecekan / tindakan teknisi sebelum mengganti status"})
			return
		}
	}

	priority := req.Priority
	if priority == "" {
		priority = existing.Priority
	}

	in := repository.UpdateHandlingInput{
		Status:                req.Status,
		HandlingType:          req.HandlingType,
		AssignedTo:            req.AssignedTo,
		ServiceProviderID:     req.ServiceProviderID,
		ServiceTechnicianName: strings.TrimSpace(req.ServiceTechnicianName),
		ServiceNotes:          serviceNotes,
		ServiceCost:           req.ServiceCost,
		NeedsPartReplacement:  needsPart,
		PartReplacementNotes:  partNotes,
		Priority:              priority,
		LogNote:               strings.TrimSpace(req.LogNote),
	}

	actorID := c.GetInt64("user_id")
	if err := h.Complaints.UpdateHandling(id, in, actorID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui penanganan aduan: " + err.Error()})
		return
	}

	updated, _ := h.Complaints.FindByID(id)
	logs, _ := h.Complaints.GetLogs(id)
	c.JSON(http.StatusOK, gin.H{"data": updated, "logs": logs, "message": "Penanganan aduan berhasil diperbarui"})
}

func (h *ComplaintHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}
	if err := h.Complaints.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus aduan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Aduan berhasil dihapus"})
}

func (h *ComplaintHandler) ExportCSV(c *gin.Context) {
	list, err := h.Complaints.List(repository.ComplaintFilter{
		Status:       c.Query("status"),
		HandlingType: c.Query("handling_type"),
		ReporterRole: c.Query("reporter_role"),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengekspor data"})
		return
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="laporan-aduan-kampus.csv"`)

	w := csv.NewWriter(c.Writer)
	_ = w.Write([]string{
		"Kode Tiket", "Tanggal", "Judul", "Kategori", "Prioritas",
		"Pelapor", "Role Pelapor", "Ruangan", "Gedung",
		"Status", "Kebutuhan Servis", "Ganti Part", "Rincian Part", "Petugas", "Tenaga Servis",
		"Biaya Servis (Rp)", "Catatan Penanganan", "Tanggal Selesai",
	})

	for _, item := range list {
		resolved := "-"
		if item.ResolvedAt != nil {
			resolved = item.ResolvedAt.Format("2006-01-02 15:04")
		}
		_ = w.Write([]string{
			item.TicketCode,
			item.CreatedAt.Format("2006-01-02 15:04"),
			item.Title,
			item.Category,
			item.Priority,
			item.ReporterName,
			item.ReporterRole,
			item.RoomCode + " - " + item.RoomName,
			item.RoomBuilding,
			item.Status,
			item.HandlingType,
			item.NeedsPartReplacement,
			item.PartReplacementNotes,
			item.AssignedName,
			item.ServiceTechnicianName,
			fmt.Sprintf("%.0f", item.ServiceCost),
			item.ServiceNotes,
			resolved,
		})
	}
	w.Flush()
}
