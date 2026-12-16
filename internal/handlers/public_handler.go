package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aduanfp/internal/models"
	"aduanfp/internal/realtime"
	"aduanfp/internal/repository"
	"github.com/gin-gonic/gin"
)

type PublicHandler struct {
	Complaints *repository.ComplaintRepo
	Rooms      *repository.RoomRepo
	Broker     *realtime.Broker
}

// PublicFormPage merender halaman formulir aduan publik tanpa login (hasil scan QR Code).
func (h *PublicHandler) PublicFormPage(c *gin.Context) {
	roomCode := strings.TrimSpace(c.Query("room"))
	c.HTML(http.StatusOK, "public_form.html", gin.H{
		"Title":    "Formulir Aduan Fasilitas — Bagian Umum & Perlengkapan UNEJ",
		"RoomCode": roomCode,
	})
}

// TrackTicketPage merender halaman publik untuk cek status aduan melalui nomor tiket.
func (h *PublicHandler) TrackTicketPage(c *gin.Context) {
	kode := strings.TrimSpace(c.Query("kode"))
	c.HTML(http.StatusOK, "track_ticket.html", gin.H{
		"Title":      "Cek Status Aduan (Tiket) — Bagian Umum & Perlengkapan UNEJ",
		"TicketCode": kode,
	})
}

// NextTicketPreview mengembalikan estimasi nomor tiket otomatis berikutnya untuk ditampilkan di kolom tiket form.
func (h *PublicHandler) NextTicketPreview(c *gin.Context) {
	code, err := h.Complaints.GenerateTicketCode()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat preview tiket"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"next_ticket": code})
}

// TrackTicketAPI mengembalikan detail tiket & timeline riwayat progres berdasarkan kode tiket (publik tanpa login).
func (h *PublicHandler) TrackTicketAPI(c *gin.Context) {
	code := strings.TrimSpace(c.Param("code"))
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nomor tiket wajib dimasukkan"})
		return
	}
	item, err := h.Complaints.FindByTicketCode(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Nomor tiket '" + code + "' tidak ditemukan. Periksa kembali kode tiket Anda."})
		return
	}
	logs, _ := h.Complaints.GetLogs(item.ID)
	c.JSON(http.StatusOK, gin.H{
		"data": item,
		"logs": logs,
	})
}

// PublicRooms mengembalikan daftar ruangan aktif agar bisa dipilih di form publik.
func (h *PublicHandler) PublicRooms(c *gin.Context) {
	rooms, err := h.Rooms.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat data ruangan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rooms})
}

// SaveUploadedImage menyimpan file gambar/screenshot ke folder uploads/ dan mengembalikan URL publiknya.
func SaveUploadedImage(c *gin.Context, fieldName string) (string, error) {
	fileHeader, err := c.FormFile(fieldName)
	if err != nil {
		// Tidak wajib jika tidak ada file yang diupload
		return "", nil
	}

	const maxBytes = 10 << 20 // 10 MB
	if fileHeader.Size > maxBytes {
		return "", fmt.Errorf("ukuran gambar terlalu besar (maksimal 10 MB)")
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	allowedExt := map[string]bool{
		".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".gif": true,
	}
	if !allowedExt[ext] {
		return "", fmt.Errorf("format gambar tidak didukung (gunakan JPG, PNG, atau WEBP)")
	}

	if err := os.MkdirAll("uploads", 0o755); err != nil {
		return "", fmt.Errorf("gagal menyiapkan folder uploads")
	}

	filename := fmt.Sprintf("aduan-%d%s", time.Now().UnixNano(), ext)
	dst := filepath.Join("uploads", filename)
	if err := c.SaveUploadedFile(fileHeader, dst); err != nil {
		return "", fmt.Errorf("gagal menyimpan gambar: %w", err)
	}
	return "/uploads/" + filename, nil
}

// CreatePublicComplaint menerima laporan aduan publik tanpa login (multipart/form-data dengan foto/screenshot).
func (h *PublicHandler) CreatePublicComplaint(c *gin.Context) {
	reporterName := strings.TrimSpace(c.PostForm("reporter_name"))
	reporterRole := strings.TrimSpace(c.PostForm("reporter_role"))
	reporterNim := strings.TrimSpace(c.PostForm("reporter_nim"))
	reporterPhone := strings.TrimSpace(c.PostForm("reporter_phone"))
	title := strings.TrimSpace(c.PostForm("title"))
	description := strings.TrimSpace(c.PostForm("description"))
	category := strings.TrimSpace(c.PostForm("category"))
	priority := strings.TrimSpace(c.PostForm("priority"))
	roomID, _ := strconv.ParseInt(c.PostForm("room_id"), 10, 64)

	if reporterName == "" || title == "" || description == "" || category == "" || roomID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama pelapor, ruangan, kategori, judul, dan deskripsi wajib diisi"})
		return
	}
	validRoles := map[string]bool{"mahasiswa": true, "dosen": true, "tendik": true}
	if !validRoles[reporterRole] {
		reporterRole = "mahasiswa"
	}
	if priority == "" {
		priority = "sedang"
	}

	photoURL, err := SaveUploadedImage(c, "photo")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ticketCode, err := h.Complaints.GenerateTicketCode()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat kode tiket"})
		return
	}

	item := &models.Complaint{
		TicketCode:     ticketCode,
		Title:          title,
		Description:    description,
		Category:       category,
		Priority:       priority,
		ReporterID:     0, // Publik tanpa login
		ReporterName:   reporterName,
		ReporterRole:   reporterRole,
		ReporterNimNip: reporterNim,
		ReporterPhone:  reporterPhone,
		PhotoURL:       photoURL,
		RoomID:         roomID,
	}

	id, err := h.Complaints.Create(item, 0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan laporan: " + err.Error()})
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
			Source:       "public",
			CreatedAt:    created.CreatedAt,
		})
	}

	c.JSON(http.StatusCreated, gin.H{
		"data":    created,
		"message": "Laporan berhasil dikirim dengan nomor tiket " + ticketCode,
	})
}

// StreamNotifications mengirimkan event notifikasi aduan baru secara LIVE via Server-Sent Events (SSE).
func (h *PublicHandler) StreamNotifications(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	ch := h.Broker.Subscribe()
	defer h.Broker.Unsubscribe(ch)

	// Heartbeat setiap 25 detik agar koneksi tetap hidup
	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()

	ctx := c.Request.Context()
	c.Stream(func(w io.Writer) bool {
		select {
		case <-ctx.Done():
			return false
		case msg, ok := <-ch:
			if !ok {
				return false
			}
			c.SSEvent("new_complaint", string(msg))
			return true
		case <-ticker.C:
			c.SSEvent("ping", "ok")
			return true
		}
	})
}

// RecentNotifications mengembalikan riwayat notifikasi terbaru untuk inisialisasi dropdown lonceng admin.
func (h *PublicHandler) RecentNotifications(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"data": h.Broker.Recent()})
}
