package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"aduanfp/internal/auth"
	"aduanfp/internal/models"
	"aduanfp/internal/repository"
	"github.com/gin-gonic/gin"
)

type MasterHandler struct {
	Rooms            *repository.RoomRepo
	ServiceProviders *repository.ServiceProviderRepo
	Users            *repository.UserRepo
}

// --- ROOMS ---

func (h *MasterHandler) ListRooms(c *gin.Context) {
	rooms, err := h.Rooms.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat data ruangan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rooms})
}

func (h *MasterHandler) CreateRoom(c *gin.Context) {
	var rm models.Room
	if err := c.ShouldBindJSON(&rm); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data ruangan tidak valid"})
		return
	}
	if rm.Status == "" {
		rm.Status = "aktif"
	}
	id, err := h.Rooms.Create(&rm)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Gagal menambah ruangan (kode ruang mungkin sudah ada)"})
		return
	}
	rm.ID = id
	c.JSON(http.StatusCreated, gin.H{"data": rm, "message": "Ruangan berhasil ditambahkan"})
}

func (h *MasterHandler) UpdateRoom(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}
	var rm models.Room
	if err := c.ShouldBindJSON(&rm); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data ruangan tidak valid"})
		return
	}
	rm.ID = id
	if err := h.Rooms.Update(&rm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui ruangan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rm, "message": "Ruangan berhasil diperbarui"})
}

func (h *MasterHandler) DeleteRoom(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}
	if err := h.Rooms.Delete(id); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Ruangan tidak dapat dihapus karena masih digunakan pada data aduan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Ruangan berhasil dihapus"})
}

// --- SERVICE PROVIDERS (TENAGA SERVIS) ---

func (h *MasterHandler) ListServiceProviders(c *gin.Context) {
	list, err := h.ServiceProviders.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat tenaga servis"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func (h *MasterHandler) CreateServiceProvider(c *gin.Context) {
	var sp models.ServiceProvider
	if err := c.ShouldBindJSON(&sp); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tenaga servis tidak valid"})
		return
	}
	sp.Active = true
	id, err := h.ServiceProviders.Create(&sp)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambah tenaga servis"})
		return
	}
	sp.ID = id
	c.JSON(http.StatusCreated, gin.H{"data": sp, "message": "Tenaga servis berhasil ditambahkan"})
}

func (h *MasterHandler) UpdateServiceProvider(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}
	var sp models.ServiceProvider
	if err := c.ShouldBindJSON(&sp); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid"})
		return
	}
	sp.ID = id
	if err := h.ServiceProviders.Update(&sp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui tenaga servis"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": sp, "message": "Tenaga servis berhasil diperbarui"})
}

func (h *MasterHandler) DeleteServiceProvider(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}
	if err := h.ServiceProviders.Delete(id); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Tenaga servis tidak dapat dihapus karena masih tercatat di aduan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Tenaga servis berhasil dihapus"})
}

// --- USERS & WORKERS ---

func (h *MasterHandler) ListUsers(c *gin.Context) {
	users, err := h.Users.List(c.Query("role"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat daftar pengguna"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": users})
}

func (h *MasterHandler) ListWorkers(c *gin.Context) {
	workers, err := h.Users.ListWorkers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat daftar petugas"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": workers})
}

func (h *MasterHandler) CreateUser(c *gin.Context) {
	var name, email, password, role, nimNip, unitKerja, phone, whatsapp, empStatus, specialty, photoURL string

	if strings.HasPrefix(c.GetHeader("Content-Type"), "multipart/form-data") {
		name = strings.TrimSpace(c.PostForm("name"))
		email = strings.TrimSpace(strings.ToLower(c.PostForm("email")))
		password = c.PostForm("password")
		role = strings.TrimSpace(c.PostForm("role"))
		nimNip = strings.TrimSpace(c.PostForm("nim_nip"))
		unitKerja = strings.TrimSpace(c.PostForm("unit_kerja"))
		phone = strings.TrimSpace(c.PostForm("phone"))
		whatsapp = strings.TrimSpace(c.PostForm("whatsapp"))
		empStatus = strings.TrimSpace(c.PostForm("employment_status"))
		specialty = strings.TrimSpace(c.PostForm("specialty"))

		var err error
		photoURL, err = SaveUploadedImage(c, "photo")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if name == "" || email == "" || len(password) < 6 || role == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Nama, email, role, dan password (min 6 karakter) wajib diisi"})
			return
		}
	} else {
		var req struct {
			Name             string `json:"name" binding:"required"`
			Email            string `json:"email" binding:"required,email"`
			Password         string `json:"password" binding:"required,min=6"`
			Role             string `json:"role" binding:"required"`
			NimNip           string `json:"nim_nip"`
			UnitKerja        string `json:"unit_kerja"`
			Phone            string `json:"phone"`
			WhatsApp         string `json:"whatsapp"`
			EmploymentStatus string `json:"employment_status"`
			Specialty        string `json:"specialty"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Lengkapi data pengguna (password min 6 karakter)"})
			return
		}
		name = strings.TrimSpace(req.Name)
		email = strings.TrimSpace(strings.ToLower(req.Email))
		password = req.Password
		role = req.Role
		nimNip = strings.TrimSpace(req.NimNip)
		unitKerja = strings.TrimSpace(req.UnitKerja)
		phone = strings.TrimSpace(req.Phone)
		whatsapp = strings.TrimSpace(req.WhatsApp)
		empStatus = strings.TrimSpace(req.EmploymentStatus)
		specialty = strings.TrimSpace(req.Specialty)
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memproses password"})
		return
	}
	u := &models.User{
		Name:             name,
		Email:            email,
		PasswordHash:     hash,
		Role:             role,
		NimNip:           nimNip,
		UnitKerja:        unitKerja,
		Phone:            phone,
		WhatsApp:         whatsapp,
		EmploymentStatus: empStatus,
		PhotoURL:         photoURL,
		Specialty:        specialty,
	}
	id, err := h.Users.Create(u)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email sudah digunakan"})
		return
	}
	u.ID = id
	c.JSON(http.StatusCreated, gin.H{"data": u, "message": "Pengguna berhasil ditambahkan"})
}

func (h *MasterHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}
	existing, err := h.Users.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pengguna tidak ditemukan"})
		return
	}

	u := *existing
	updatePass := false

	if strings.HasPrefix(c.GetHeader("Content-Type"), "multipart/form-data") {
		if v := strings.TrimSpace(c.PostForm("name")); v != "" {
			u.Name = v
		}
		if v := strings.TrimSpace(strings.ToLower(c.PostForm("email"))); v != "" {
			u.Email = v
		}
		if v := strings.TrimSpace(c.PostForm("role")); v != "" {
			u.Role = v
		}
		u.NimNip = strings.TrimSpace(c.PostForm("nim_nip"))
		u.UnitKerja = strings.TrimSpace(c.PostForm("unit_kerja"))
		u.Phone = strings.TrimSpace(c.PostForm("phone"))
		u.WhatsApp = strings.TrimSpace(c.PostForm("whatsapp"))
		u.EmploymentStatus = strings.TrimSpace(c.PostForm("employment_status"))
		u.Specialty = strings.TrimSpace(c.PostForm("specialty"))

		if pass := c.PostForm("password"); pass != "" {
			if len(pass) < 6 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Password baru minimal 6 karakter"})
				return
			}
			hash, err := auth.HashPassword(pass)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memproses password"})
				return
			}
			u.PasswordHash = hash
			updatePass = true
		}

		photoURL, err := SaveUploadedImage(c, "photo")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if photoURL != "" {
			u.PhotoURL = photoURL
		}
	} else {
		var req struct {
			Name             string `json:"name"`
			Email            string `json:"email"`
			Password         string `json:"password"`
			Role             string `json:"role"`
			NimNip           string `json:"nim_nip"`
			UnitKerja        string `json:"unit_kerja"`
			Phone            string `json:"phone"`
			WhatsApp         string `json:"whatsapp"`
			EmploymentStatus string `json:"employment_status"`
			Specialty        string `json:"specialty"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid"})
			return
		}
		if req.Name != "" {
			u.Name = strings.TrimSpace(req.Name)
		}
		if req.Email != "" {
			u.Email = strings.TrimSpace(strings.ToLower(req.Email))
		}
		if req.Role != "" {
			u.Role = req.Role
		}
		u.NimNip = strings.TrimSpace(req.NimNip)
		u.UnitKerja = strings.TrimSpace(req.UnitKerja)
		u.Phone = strings.TrimSpace(req.Phone)
		u.WhatsApp = strings.TrimSpace(req.WhatsApp)
		u.EmploymentStatus = strings.TrimSpace(req.EmploymentStatus)
		u.Specialty = strings.TrimSpace(req.Specialty)
		if req.Password != "" {
			if len(req.Password) < 6 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Password baru minimal 6 karakter"})
				return
			}
			hash, _ := auth.HashPassword(req.Password)
			u.PasswordHash = hash
			updatePass = true
		}
	}

	if err := h.Users.UpdateFull(&u, updatePass); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Gagal memperbarui pengguna (email mungkin sudah dipakai)"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": u, "message": "Data pengguna berhasil diperbarui"})
}

func (h *MasterHandler) DeleteUser(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}
	if id == c.GetInt64("user_id") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tidak dapat menghapus akun yang sedang digunakan login"})
		return
	}
	if err := h.Users.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus pengguna: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Pengguna berhasil dihapus"})
}

// --- EMPLOYMENT STATUS CATEGORIES (CS, P3K, dll.) ---

func (h *MasterHandler) ListEmploymentStatuses(c *gin.Context) {
	list, err := h.Users.ListEmploymentStatuses()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat kategori status"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func (h *MasterHandler) CreateEmploymentStatus(c *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama kategori status wajib diisi"})
		return
	}
	name := strings.TrimSpace(req.Name)
	id, err := h.Users.CreateEmploymentStatus(name)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Kategori status '" + name + "' sudah ada"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"data":    models.EmploymentStatus{ID: id, Name: name},
		"message": "Kategori status '" + name + "' berhasil ditambahkan",
	})
}

func (h *MasterHandler) DeleteEmploymentStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}
	if err := h.Users.DeleteEmploymentStatus(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus kategori status"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Kategori status dihapus"})
}
