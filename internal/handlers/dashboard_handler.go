package handlers

import (
	"net/http"

	"aduanfp/internal/auth"
	"aduanfp/internal/repository"
	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	Complaints *repository.ComplaintRepo
}

func (h *DashboardHandler) GetStats(c *gin.Context) {
	role := c.GetString("user_role")
	uid := c.GetInt64("user_id")

	// Scope: staff melihat semua data kampus; pelapor bisa memilih "mine" atau "all" (default semua statistik kampus agar transparan, atau miliknya sendiri)
	scope := c.Query("scope")
	var reporterID int64
	if !auth.IsStaffRole(role) && scope == "mine" {
		reporterID = uid
	}

	data, err := h.Complaints.GetDashboard(reporterID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat ringkasan dashboard: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}
