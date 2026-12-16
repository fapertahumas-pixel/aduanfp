# AduanFP — Sistem Manajemen Aduan & Servis Fasilitas Kampus

Aplikasi fullstack berbasis **Golang (Gin Framework)** dengan database **SQL murni (`database/sql` + SQLite)** dan antarmuka modern (**Tailwind CSS + Chart.js + Plus Jakarta Sans & Inter**).

## Fitur Utama

1. **Multi-Role Pelapor & Pelaksana**
   - **Pelapor**: Mahasiswa, Dosen, dan Tendik dapat mengirim laporan aduan fasilitas serta memantau progres penanganan.
   - **Petugas / Teknisi**: Mengerjakan aduan, menentukan apakah **Bisa Diatasi Sendiri** atau **Perlu Servis**, mengisi nama tenaga servis, biaya, dan catatan hasil pengerjaan.
   - **Admin / Koordinator**: Akses penuh ke dashboard analitik, penugasan petugas, master data ruangan, master tenaga servis (internal & vendor eksternal), manajemen pengguna & role, serta ekspor laporan CSV.
2. **Kebutuhan Servis & Tenaga Servis**
   - Klasifikasi penanganan: `belum_ditentukan`, `atasi_sendiri` (penanganan internal), atau `perlu_servis` (servis khusus/vendor eksternal).
   - Pencatatan tenaga yang melakukan servis, unit/vendor, catatan tindakan, estimasi/biaya servis, dan riwayat log (`complaint_logs`).
3. **Dashboard Ringkasan & Grafik Pekerjaan Selesai**
   - Ringkasan KPI: Total Aduan, Menunggu, Sedang Diproses, Atasi Sendiri, Perlu Servis (+ total biaya), dan Pekerjaan Selesai (% tingkat penyelesaian).
   - Grafik interaktif (Chart.js):
     - Tren Aduan Masuk vs Pekerjaan Selesai per Bulan (Atasi Sendiri vs Perlu Servis).
     - Distribusi Kebutuhan Servis (Doughnut Chart).
     - Pekerjaan Selesai per Tenaga Servis / Teknisi.
     - Distribusi Aduan berdasarkan Role Pelapor (`Mahasiswa`, `Dosen`, `Tendik`) & Top Ruangan.
4. **Database SQL Murni (Tanpa ORM)**
   - Menggunakan `database/sql` bawaan Go dengan skema SQL standar di `internal/database/schema.sql`.
   - Driver default menggunakan SQLite (`modernc.org/sqlite`, pure Go tanpa CGO) sehingga langsung jalan tanpa instalasi server database tambahan, namun query SQL siap dipindahkan ke PostgreSQL atau MySQL.

## Akun Demo Bawaan

Semua akun demo menggunakan password: `password123`

| Role | Email | Hak Akses |
| :--- | :--- | :--- |
| **Admin** | `admin@kampus.ac.id` | Akses penuh + Master Data |
| **Koordinator** | `koordinator@kampus.ac.id` | Kelola aduan, penugasan, Master Data |
| **Teknisi** | `teknisi1@kampus.ac.id` | Kerjakan aduan, atur servis & tenaga servis |
| **Mahasiswa** | `mahasiswa@kampus.ac.id` | Buat & pantau aduan |
| **Dosen** | `dosen@kampus.ac.id` | Buat & pantau aduan |
| **Tendik** | `tendik@kampus.ac.id` | Buat & pantau aduan |

## Cara Menjalankan

```bash
go mod tidy
go run .
```

Buka browser di: `http://localhost:8080`
