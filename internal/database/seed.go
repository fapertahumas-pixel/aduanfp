package database

import (
	"database/sql"
	"fmt"
	"time"

	"aduanfp/internal/auth"
)

// Seed mengisi data awal demo jika database masih kosong.
func Seed(db *sql.DB) error {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	hash, err := auth.HashPassword("password123")
	if err != nil {
		return err
	}

	// 1. Seed Users (Admin, Koordinator, Teknisi, Mahasiswa, Dosen, Tendik)
	users := []struct {
		name, email, role, nimNip, unitKerja, phone, specialty string
	}{
		{"Admin Sarpras", "admin@kampus.ac.id", "admin", "ADM-001", "Bagian Sarana & Prasarana", "0812-3000-0001", "Manajemen Fasilitas"},
		{"Budi Santoso, M.T.", "koordinator@kampus.ac.id", "koordinator", "NIP-19820112", "Koordinator Layanan Kampus", "0812-3000-0002", "Supervisi Operasional"},
		{"Andi Pratama", "teknisi1@kampus.ac.id", "teknisi", "TEK-001", "Unit Pemeliharaan Kampus", "0812-3000-0003", "IT, Jaringan & Audio Visual"},
		{"Rahmat Hidayat", "teknisi2@kampus.ac.id", "teknisi", "TEK-002", "Unit Pemeliharaan Kampus", "0812-3000-0004", "Kelistrikan & AC"},
		{"Siti Nurhaliza", "mahasiswa@kampus.ac.id", "mahasiswa", "2023101045", "Prodi Teknik Informatika", "0813-4000-0001", ""},
		{"Dr. Hendra Wijaya", "dosen@kampus.ac.id", "dosen", "NIDN-04120585", "Fakultas Pertanian & Teknologi", "0813-4000-0002", ""},
		{"Rina Kartika, S.E.", "tendik@kampus.ac.id", "tendik", "NIP-19900422", "Subbag Akademik & Kemahasiswaan", "0813-4000-0003", ""},
	}

	for _, u := range users {
		_, err := db.Exec(`
			INSERT INTO users (name, email, password_hash, role, nim_nip, unit_kerja, phone, specialty)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			u.name, u.email, hash, u.role, u.nimNip, u.unitKerja, u.phone, u.specialty,
		)
		if err != nil {
			return fmt.Errorf("seed users: %w", err)
		}
	}

	// 2. Seed Rooms
	rooms := []struct {
		code, name, building, floor, category, status string
		capacity                                      int
	}{
		{"R-101", "Ruang Kuliah 101", "Gedung A (Utama)", "Lantai 1", "Ruang Kelas", "aktif", 45},
		{"R-204", "Ruang Kuliah 204", "Gedung A (Utama)", "Lantai 2", "Ruang Kelas", "aktif", 40},
		{"LAB-KOM1", "Lab Komputer Terpadu 1", "Gedung B (Laboratorium)", "Lantai 2", "Laboratorium", "aktif", 36},
		{"LAB-AGR", "Lab Bioteknologi & Agronomi", "Gedung B (Laboratorium)", "Lantai 1", "Laboratorium", "perbaikan", 30},
		{"RD-01", "Ruang Dosen Tetap", "Gedung C (Fakultas)", "Lantai 2", "Ruang Dosen", "aktif", 25},
		{"ADM-01", "Ruang Layanan Akademik & Tendik", "Gedung C (Fakultas)", "Lantai 1", "Administrasi", "aktif", 20},
		{"PERPUS-1", "Perpustakaan Pusat", "Gedung Perpustakaan", "Lantai 1", "Perpustakaan", "aktif", 120},
		{"AUD-01", "Auditorium Utama", "Gedung Serbaguna", "Lantai 1", "Fasilitas Umum", "aktif", 250},
	}

	for _, r := range rooms {
		_, err := db.Exec(`
			INSERT INTO rooms (code, name, building, floor, category, capacity, status)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			r.code, r.name, r.building, r.floor, r.category, r.capacity, r.status,
		)
		if err != nil {
			return fmt.Errorf("seed rooms: %w", err)
		}
	}

	// 3. Seed Service Providers (Tenaga Servis Internal & Eksternal)
	providers := []struct {
		name, typ, specialty, company, phone, email string
	}{
		{"Andi Pratama (Tim IT Internal)", "internal", "IT, Jaringan & Proyektor", "Unit Pemeliharaan Kampus", "0812-3000-0003", "teknisi1@kampus.ac.id"},
		{"Rahmat Hidayat (Tim ME Internal)", "internal", "Kelistrikan, AC & Plafon", "Unit Pemeliharaan Kampus", "0812-3000-0004", "teknisi2@kampus.ac.id"},
		{"CV Sejuk Abadi Teknik", "eksternal", "Servis Kompresor & Unit AC", "CV Sejuk Abadi Teknik", "0811-2233-4455", "cs@sejukabadi.co.id"},
		{"PT Solusi Visual Nusantara", "eksternal", "Servis Proyektor & Audio System", "PT Solusi Visual Nusantara", "0811-5566-7788", "support@solusivisual.id"},
		{"Bengkel Furnitur Karya Mandiri", "eksternal", "Perbaikan Meubel & Pintu", "Karya Mandiri", "0815-9988-1122", "karyamandiri@gmail.com"},
	}

	for _, p := range providers {
		_, err := db.Exec(`
			INSERT INTO service_providers (name, type, specialty, company, phone, email, active)
			VALUES (?, ?, ?, ?, ?, ?, 1)`,
			p.name, p.typ, p.specialty, p.company, p.phone, p.email,
		)
		if err != nil {
			return fmt.Errorf("seed service_providers: %w", err)
		}
	}

	// 4. Seed Complaints across recent 5 months so Dashboard charts look rich & informative
	now := time.Now()
	daysAgo := func(d int) time.Time { return now.AddDate(0, 0, -d) }

	type seedComplaint struct {
		code, title, desc, category, priority string
		reporterID                            int64
		reporterRole                          string
		roomID                                int64
		assignedTo                            *int64
		status, handlingType                  string
		providerID                            *int64
		techName, notes                       string
		cost                                  float64
		createdAt                             time.Time
		resolvedAt                            *time.Time
	}

	i64 := func(v int64) *int64 { return &v }
	tp := func(t time.Time) *time.Time { return &t }

	samples := []seedComplaint{
		{
			code: "ADU-2026-001", title: "Proyektor LCD tidak menampilkan gambar",
			desc: "Proyektor di ruang kuliah R-101 menyala tetapi tidak mendeteksi sinyal HDMI dari laptop dosen.",
			category: "Audio Visual", priority: "tinggi",
			reporterID: 6, reporterRole: "dosen", roomID: 1,
			assignedTo: i64(3), status: "selesai", handlingType: "atasi_sendiri",
			providerID: i64(1), techName: "Andi Pratama",
			notes: "Kabel HDMI longgar dan diganti dengan kabel cadangan internal. Sudah diuji normal.",
			cost: 0, createdAt: daysAgo(115), resolvedAt: tp(daysAgo(113)),
		},
		{
			code: "ADU-2026-002", title: "AC bocor dan tidak dingin di Lab Komputer 1",
			desc: "Unit AC sebelah barat meneteskan air ke dekat meja PC mahasiswa dan suhu ruangan panas.",
			category: "AC & Pendingin", priority: "darurat",
			reporterID: 5, reporterRole: "mahasiswa", roomID: 3,
			assignedTo: i64(4), status: "selesai", handlingType: "perlu_servis",
			providerID: i64(3), techName: "Dedi Kurniawan (CV Sejuk Abadi)",
			notes: "Perlu cuci besar, penggantian kapasitor, dan isi ulang freon R32 oleh vendor eksternal.",
			cost: 650000, createdAt: daysAgo(105), resolvedAt: tp(daysAgo(102)),
		},
		{
			code: "ADU-2026-003", title: "Koneksi Wi-Fi sering terputus di Ruang Dosen",
			desc: "Access point di Ruang Dosen sering disconnect saat jam sibuk perkuliahan.",
			category: "IT & Jaringan", priority: "sedang",
			reporterID: 6, reporterRole: "dosen", roomID: 5,
			assignedTo: i64(3), status: "selesai", handlingType: "atasi_sendiri",
			providerID: i64(1), techName: "Andi Pratama",
			notes: "Reset konfigurasi channel AP dan update firmware MikroTik oleh tim IT internal.",
			cost: 0, createdAt: daysAgo(92), resolvedAt: tp(daysAgo(91)),
		},
		{
			code: "ADU-2026-004", title: "Lampu TL berkedip dan mati sebagian di R-204",
			desc: "3 dari 6 lampu ruangan mati sehingga sudut belakang ruang kelas terlalu gelap.",
			category: "Kelistrikan", priority: "sedang",
			reporterID: 5, reporterRole: "mahasiswa", roomID: 2,
			assignedTo: i64(4), status: "selesai", handlingType: "atasi_sendiri",
			providerID: i64(2), techName: "Rahmat Hidayat",
			notes: "Penggantian 3 buah lampu LED tube 18W dari stok gudang sarpras.",
			cost: 135000, createdAt: daysAgo(78), resolvedAt: tp(daysAgo(77)),
		},
		{
			code: "ADU-2026-005", title: "Kursi pelayanan dan meja loket akademik rusak",
			desc: "Engsel laci loket patah dan 2 kursi tunggu patah bagian sandarannya.",
			category: "Sarana & Meubel", priority: "sedang",
			reporterID: 7, reporterRole: "tendik", roomID: 6,
			assignedTo: i64(4), status: "selesai", handlingType: "perlu_servis",
			providerID: i64(5), techName: "Pak Slamet (Karya Mandiri)",
			notes: "Pengelasan rangka kursi dan penggantian rel laci oleh bengkel furnitur.",
			cost: 420000, createdAt: daysAgo(65), resolvedAt: tp(daysAgo(61)),
		},
		{
			code: "ADU-2026-006", title: "Sound system Auditorium berdengung saat seminar",
			desc: "Mixer audio mengeluarkan noise keras pada channel mic wireless 1 dan 2.",
			category: "Audio Visual", priority: "tinggi",
			reporterID: 7, reporterRole: "tendik", roomID: 8,
			assignedTo: i64(3), status: "selesai", handlingType: "perlu_servis",
			providerID: i64(4), techName: "Rizal Fauzi (PT Solusi Visual)",
			notes: "Penggantian modul receiver wireless dan kalibrasi mixer audio.",
			cost: 1250000, createdAt: daysAgo(52), resolvedAt: tp(daysAgo(49)),
		},
		{
			code: "ADU-2026-007", title: "PC nomor 12 dan 14 gagal booting di Lab Komputer 1",
			desc: "Muncul layar biru (BSOD) saat mahasiswa membuka software praktikum.",
			category: "IT & Jaringan", priority: "tinggi",
			reporterID: 5, reporterRole: "mahasiswa", roomID: 3,
			assignedTo: i64(3), status: "selesai", handlingType: "atasi_sendiri",
			providerID: i64(1), techName: "Andi Pratama",
			notes: "Reinstall OS image lab dan pembersihan RAM. Berfungsi normal.",
			cost: 0, createdAt: daysAgo(40), resolvedAt: tp(daysAgo(39)),
		},
		{
			code: "ADU-2026-008", title: "Stop kontak meja baca Perpustakaan longgar",
			desc: "Beberapa colokan listrik di area meja baca lantai 1 tidak mengalirkan arus.",
			category: "Kelistrikan", priority: "sedang",
			reporterID: 5, reporterRole: "mahasiswa", roomID: 7,
			assignedTo: i64(4), status: "selesai", handlingType: "atasi_sendiri",
			providerID: i64(2), techName: "Rahmat Hidayat",
			notes: "Penggantian terminal stop kontak dan pengecekan MCB.",
			cost: 95000, createdAt: daysAgo(28), resolvedAt: tp(daysAgo(27)),
		},
		{
			code: "ADU-2026-009", title: "AC Ruang Dosen mengeluarkan bau tidak sedap",
			desc: "Saat dinyalakan pagi hari, AC mengeluarkan bau lembab dan aliran angin melemah.",
			category: "AC & Pendingin", priority: "sedang",
			reporterID: 6, reporterRole: "dosen", roomID: 5,
			assignedTo: i64(4), status: "selesai", handlingType: "perlu_servis",
			providerID: i64(3), techName: "Dedi Kurniawan (CV Sejuk Abadi)",
			notes: "Pembersihan evaporator, blower, dan saluran drainase.",
			cost: 300000, createdAt: daysAgo(18), resolvedAt: tp(daysAgo(16)),
		},
		{
			code: "ADU-2026-010", title: "Saluran air wastafel Lab Bioteknologi tersumbat",
			desc: "Air menggenang di bak cuci alat praktikum sehingga praktikum terhambat.",
			category: "Kebersihan & Sanitasi", priority: "tinggi",
			reporterID: 6, reporterRole: "dosen", roomID: 4,
			assignedTo: i64(4), status: "selesai", handlingType: "atasi_sendiri",
			providerID: i64(2), techName: "Rahmat Hidayat",
			notes: "Pembersihan pipa sifon dan penggantian seal karet.",
			cost: 50000, createdAt: daysAgo(11), resolvedAt: tp(daysAgo(10)),
		},
		{
			code: "ADU-2026-011", title: "Kompresor AC Lab Bioteknologi mati total",
			desc: "Unit outdoor bergetar keras lalu mati, indikator error E4 berkedip.",
			category: "AC & Pendingin", priority: "darurat",
			reporterID: 6, reporterRole: "dosen", roomID: 4,
			assignedTo: i64(4), status: "perlu_servis", handlingType: "perlu_servis",
			providerID: i64(3), techName: "Tim Teknisi CV Sejuk Abadi",
			notes: "Menunggu pengiriman sparepart PCB modul outdoor dari vendor.",
			cost: 1450000, createdAt: daysAgo(4), resolvedAt: nil,
		},
		{
			code: "ADU-2026-012", title: "Printer dokumen layanan akademik paper jam terus-menerus",
			desc: "Printer utama di loket subbag akademik tidak bisa menarik kertas HVS.",
			category: "IT & Jaringan", priority: "tinggi",
			reporterID: 7, reporterRole: "tendik", roomID: 6,
			assignedTo: i64(3), status: "diproses", handlingType: "atasi_sendiri",
			providerID: i64(1), techName: "Andi Pratama",
			notes: "Sedang pembersihan roller penarik kertas dan kalibrasi sensor.",
			cost: 0, createdAt: daysAgo(2), resolvedAt: nil,
		},
		{
			code: "ADU-2026-013", title: "Kunci pintu belakang Ruang Kuliah 204 macet",
			desc: "Pintu tidak dapat dikunci dari dalam maupun luar setelah jam kuliah sore.",
			category: "Sarana & Meubel", priority: "sedang",
			reporterID: 5, reporterRole: "mahasiswa", roomID: 2,
			assignedTo: nil, status: "menunggu", handlingType: "belum_ditentukan",
			providerID: nil, techName: "",
			notes: "", cost: 0, createdAt: daysAgo(1), resolvedAt: nil,
		},
		{
			code: "ADU-2026-014", title: "Layar proyektor elektrik Auditorium macet setengah turun",
			desc: "Remote layar tidak merespon saat persiapan acara yudisium.",
			category: "Audio Visual", priority: "tinggi",
			reporterID: 7, reporterRole: "tendik", roomID: 8,
			assignedTo: i64(3), status: "ditinjau", handlingType: "belum_ditentukan",
			providerID: nil, techName: "",
			notes: "Akan dicek apakah cukup reset motor internal atau perlu panggil vendor.",
			cost: 0, createdAt: now, resolvedAt: nil,
		},
	}

	for _, s := range samples {
		res, err := db.Exec(`
			INSERT INTO complaints (
				ticket_code, title, description, category, priority,
				reporter_id, reporter_role, room_id, assigned_to,
				status, handling_type, service_provider_id, service_technician_name,
				service_notes, service_cost, created_at, updated_at, resolved_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			s.code, s.title, s.desc, s.category, s.priority,
			s.reporterID, s.reporterRole, s.roomID, s.assignedTo,
			s.status, s.handlingType, s.providerID, s.techName,
			s.notes, s.cost, s.createdAt, s.createdAt, s.resolvedAt,
		)
		if err != nil {
			return fmt.Errorf("seed complaints (%s): %w", s.code, err)
		}
		cid, _ := res.LastInsertId()
		_, _ = db.Exec(`
			INSERT INTO complaint_logs (complaint_id, actor_id, action, note, created_at)
			VALUES (?, ?, 'Aduan Dibuat', ?, ?)`,
			cid, s.reporterID, "Laporan dikirim oleh "+s.reporterRole, s.createdAt,
		)
		if s.status == "selesai" && s.resolvedAt != nil && s.assignedTo != nil {
			_, _ = db.Exec(`
				INSERT INTO complaint_logs (complaint_id, actor_id, action, note, created_at)
				VALUES (?, ?, 'Pekerjaan Selesai', ?, ?)`,
				cid, *s.assignedTo, s.notes, *s.resolvedAt,
			)
		}
	}

	return nil
}
