package handlers

import (
	"net/http"
	"strings"

	"aduanfp/internal/auth"
	"aduanfp/internal/models"
	"aduanfp/internal/repository"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	Users     *repository.UserRepo
	JWTSecret string
}

type loginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type registerReq struct {
	Name      string `json:"name" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=6"`
	Role      string `json:"role" binding:"required"`
	NimNip    string `json:"nim_nip"`
	UnitKerja string `json:"unit_kerja"`
	Phone     string `json:"phone"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email dan password wajib diisi dengan benar"})
		return
	}

	user, err := h.Users.FindByEmail(strings.TrimSpace(strings.ToLower(req.Email)))
	if err != nil || !auth.CheckPassword(user.PasswordHash, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Email atau password salah"})
		return
	}

	token, err := auth.GenerateToken(h.JWTSecret, user.ID, user.Email, user.Name, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat sesi login"})
		return
	}

	c.SetCookie(auth.CookieName, token, 86400, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user":  user,
	})
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Lengkapi data pendaftaran (password minimal 6 karakter)"})
		return
	}

	// Publik hanya boleh daftar sebagai mahasiswa, dosen, atau tendik
	allowedPublic := map[string]bool{"mahasiswa": true, "dosen": true, "tendik": true}
	if !allowedPublic[req.Role] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Pendaftaran mandiri hanya tersedia untuk Mahasiswa, Dosen, atau Tendik"})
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
	}

	id, err := h.Users.Create(u)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email sudah terdaftar"})
		return
	}
	u.ID = id

	token, _ := auth.GenerateToken(h.JWTSecret, u.ID, u.Email, u.Name, u.Role)
	c.SetCookie(auth.CookieName, token, 86400, "/", "", false, true)
	c.JSON(http.StatusCreated, gin.H{"token": token, "user": u})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	c.SetCookie(auth.CookieName, "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "Berhasil logout"})
}

func (h *AuthHandler) Me(c *gin.Context) {
	uid := c.GetInt64("user_id")
	user, err := h.Users.FindByID(uid)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Pengguna tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}
