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

type adminCreateUserReq struct {
	Name      string `json:"name" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=6"`
	Role      string `json:"role" binding:"required"`
	NimNip    string `json:"nim_nip"`
	UnitKerja string `json:"unit_kerja"`
	Phone     string `json:"phone"`
	Specialty string `json:"specialty"`
}

func (h *MasterHandler) CreateUser(c *gin.Context) {
	var req adminCreateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Lengkapi data pengguna (password min 6 karakter)"})
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memproses password"})
		return
	}
	u := &models.User{
		Name:         strings.TrimSpace(req.Name),
		Email:        strings.TrimSpace(strings.ToLower(req.Email)),
		PasswordHash: hash,
		Role:         req.Role,
		NimNip:       strings.TrimSpace(req.NimNip),
		UnitKerja:    strings.TrimSpace(req.UnitKerja),
		Phone:        strings.TrimSpace(req.Phone),
		Specialty:    strings.TrimSpace(req.Specialty),
	}
	id, err := h.Users.Create(u)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email sudah digunakan"})
		return
	}
	u.ID = id
	c.JSON(http.StatusCreated, gin.H{"data": u, "message": "Pengguna berhasil ditambahkan"})
}

type updateUserRoleReq struct {
	Role      string `json:"role" binding:"required"`
	UnitKerja string `json:"unit_kerja"`
	Phone     string `json:"phone"`
	Specialty string `json:"specialty"`
}

func (h *MasterHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}
	var req updateUserRoleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid"})
		return
	}
	if err := h.Users.UpdateRoleAndInfo(id, req.Role, req.UnitKerja, req.Phone, req.Specialty); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui pengguna"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Role dan data pengguna diperbarui"})
}
