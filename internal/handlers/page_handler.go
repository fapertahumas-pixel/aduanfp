package handlers

import (
	"net/http"

	"aduanfp/internal/auth"
	"github.com/gin-gonic/gin"
)

type PageHandler struct {
	JWTSecret string
}

func (h *PageHandler) LoginPage(c *gin.Context) {
	if token := auth.ExtractToken(c); token != "" {
		if _, err := auth.ParseToken(h.JWTSecret, token); err == nil {
			c.Redirect(http.StatusFound, "/")
			return
		}
	}
	c.HTML(http.StatusOK, "login.html", gin.H{
		"Title": "Masuk - AduanFP Kampus",
	})
}

func (h *PageHandler) AppPage(c *gin.Context) {
	token := auth.ExtractToken(c)
	if token == "" {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	claims, err := auth.ParseToken(h.JWTSecret, token)
	if err != nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	c.HTML(http.StatusOK, "app.html", gin.H{
		"Title":    "AduanFP — Sistem Laporan & Servis Fasilitas Kampus",
		"UserName": claims.Name,
		"UserRole": claims.Role,
	})
}
