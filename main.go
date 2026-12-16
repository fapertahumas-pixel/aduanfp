package main

import (
	"log"

	"aduanfp/internal/auth"
	"aduanfp/internal/config"
	"aduanfp/internal/database"
	"aduanfp/internal/handlers"
	"aduanfp/internal/repository"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	// Buka database SQL murni (SQLite) & jalankan skema + seed awal
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("Gagal inisialisasi database: %v", err)
	}
	defer db.Close()

	if err := database.Seed(db); err != nil {
		log.Fatalf("Gagal mengisi data awal: %v", err)
	}

	// Repositories
	userRepo := &repository.UserRepo{DB: db}
	roomRepo := &repository.RoomRepo{DB: db}
	spRepo := &repository.ServiceProviderRepo{DB: db}
	complaintRepo := &repository.ComplaintRepo{DB: db}

	// Handlers
	authH := &handlers.AuthHandler{Users: userRepo, JWTSecret: cfg.JWTSecret}
	dashH := &handlers.DashboardHandler{Complaints: complaintRepo}
	compH := &handlers.ComplaintHandler{Complaints: complaintRepo}
	masterH := &handlers.MasterHandler{Rooms: roomRepo, ServiceProviders: spRepo, Users: userRepo}
	pageH := &handlers.PageHandler{JWTSecret: cfg.JWTSecret}

	r := gin.Default()
	r.LoadHTMLGlob("web/templates/*")
	r.Static("/static", "web/static")

	// Halaman Web (Fullstack Monolith Go)
	r.GET("/login", pageH.LoginPage)
	r.GET("/", pageH.AppPage)

	// Public Auth API
	api := r.Group("/api")
	{
		api.POST("/auth/login", authH.Login)
		api.POST("/auth/register", authH.Register)
		api.POST("/auth/logout", authH.Logout)
	}

	// Protected API (membutuhkan login)
	protected := api.Group("")
	protected.Use(auth.AuthMiddleware(cfg.JWTSecret))
	{
		protected.GET("/auth/me", authH.Me)
		protected.GET("/dashboard", dashH.GetStats)

		// Aduan
		protected.GET("/complaints", compH.List)
		protected.GET("/complaints/export/csv", auth.RequireRoles("admin", "koordinator", "teknisi"), compH.ExportCSV)
		protected.GET("/complaints/:id", compH.Detail)
		protected.POST("/complaints", compH.Create)
		protected.PUT("/complaints/:id/handling", auth.RequireRoles("admin", "koordinator", "teknisi"), compH.UpdateHandling)
		protected.DELETE("/complaints/:id", auth.RequireRoles("admin", "koordinator"), compH.Delete)

		// Master Data (Read untuk semua role yang login agar bisa pilih ruang/tenaga servis)
		protected.GET("/rooms", masterH.ListRooms)
		protected.GET("/service-providers", masterH.ListServiceProviders)
		protected.GET("/workers", masterH.ListWorkers)

		// Master Data Write (khusus Admin & Koordinator)
		admin := protected.Group("")
		admin.Use(auth.RequireRoles("admin", "koordinator"))
		{
			admin.POST("/rooms", masterH.CreateRoom)
			admin.PUT("/rooms/:id", masterH.UpdateRoom)
			admin.DELETE("/rooms/:id", masterH.DeleteRoom)

			admin.POST("/service-providers", masterH.CreateServiceProvider)
			admin.PUT("/service-providers/:id", masterH.UpdateServiceProvider)
			admin.DELETE("/service-providers/:id", masterH.DeleteServiceProvider)

			admin.GET("/users", masterH.ListUsers)
			admin.POST("/users", masterH.CreateUser)
			admin.PUT("/users/:id", masterH.UpdateUser)
		}
	}

	log.Printf("AduanFP berjalan di http://localhost:%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
