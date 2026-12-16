-- Skema Database SQL Murni (SQLite / kompatibel standar SQL)
-- Aplikasi AduanFP - Sistem Manajemen Aduan & Servis Fasilitas Kampus

PRAGMA foreign_keys = ON;

-- 1. Tabel Pengguna (Mahasiswa, Dosen, Tendik, Teknisi, Koordinator, Admin)
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK(role IN ('admin', 'koordinator', 'teknisi', 'mahasiswa', 'dosen', 'tendik')),
    nim_nip TEXT DEFAULT '',
    unit_kerja TEXT DEFAULT '',
    phone TEXT DEFAULT '',
    whatsapp TEXT DEFAULT '',
    employment_status TEXT DEFAULT '',
    photo_url TEXT DEFAULT '',
    specialty TEXT DEFAULT '',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 1b. Tabel Kategori Status Kepegawaian / Pengguna (CS, P3K, PNS, dll. - bisa ditambah admin)
CREATE TABLE IF NOT EXISTS employment_statuses (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 2. Tabel Ruangan / Lokasi Kampus
CREATE TABLE IF NOT EXISTS rooms (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    building TEXT NOT NULL,
    floor TEXT DEFAULT 'Lantai 1',
    category TEXT NOT NULL CHECK(category IN ('Ruang Kelas', 'Laboratorium', 'Ruang Dosen', 'Administrasi', 'Perpustakaan', 'Fasilitas Umum')),
    capacity INTEGER DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'aktif' CHECK(status IN ('aktif', 'perbaikan', 'nonaktif')),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 3. Tabel Tenaga Servis (Teknisi Internal & Vendor Servis Eksternal)
CREATE TABLE IF NOT EXISTS service_providers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    type TEXT NOT NULL CHECK(type IN ('internal', 'eksternal')),
    specialty TEXT NOT NULL,
    company TEXT DEFAULT '',
    phone TEXT DEFAULT '',
    email TEXT DEFAULT '',
    active INTEGER NOT NULL DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 4. Tabel Aduan / Laporan Fasilitas
CREATE TABLE IF NOT EXISTS complaints (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ticket_code TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    category TEXT NOT NULL CHECK(category IN ('IT & Jaringan', 'Kelistrikan', 'AC & Pendingin', 'Sarana & Meubel', 'Audio Visual', 'Kebersihan & Sanitasi', 'Lainnya')),
    priority TEXT NOT NULL DEFAULT 'sedang' CHECK(priority IN ('rendah', 'sedang', 'tinggi', 'darurat')),
    reporter_id INTEGER NULL,
    reporter_role TEXT NOT NULL CHECK(reporter_role IN ('mahasiswa', 'dosen', 'tendik', 'admin', 'koordinator', 'teknisi')),
    public_reporter_name TEXT DEFAULT '',
    public_reporter_nim TEXT DEFAULT '',
    public_reporter_phone TEXT DEFAULT '',
    photo_url TEXT DEFAULT '',
    room_id INTEGER NOT NULL,
    assigned_to INTEGER NULL,
    status TEXT NOT NULL DEFAULT 'menunggu' CHECK(status IN ('menunggu', 'ditinjau', 'diproses', 'perlu_servis', 'selesai', 'ditolak')),
    handling_type TEXT NOT NULL DEFAULT 'belum_ditentukan' CHECK(handling_type IN ('belum_ditentukan', 'atasi_sendiri', 'perlu_servis')),
    service_provider_id INTEGER NULL,
    service_technician_name TEXT DEFAULT '',
    service_notes TEXT DEFAULT '',
    service_cost REAL DEFAULT 0,
    needs_part_replacement TEXT DEFAULT '',
    part_replacement_notes TEXT DEFAULT '',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    resolved_at DATETIME NULL,
    FOREIGN KEY (reporter_id) REFERENCES users(id),
    FOREIGN KEY (room_id) REFERENCES rooms(id),
    FOREIGN KEY (assigned_to) REFERENCES users(id),
    FOREIGN KEY (service_provider_id) REFERENCES service_providers(id)
);

-- 5. Tabel Riwayat / Log Penanganan Aduan
CREATE TABLE IF NOT EXISTS complaint_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    complaint_id INTEGER NOT NULL,
    actor_id INTEGER NULL,
    actor_label TEXT DEFAULT '',
    action TEXT NOT NULL,
    note TEXT DEFAULT '',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (complaint_id) REFERENCES complaints(id) ON DELETE CASCADE,
    FOREIGN KEY (actor_id) REFERENCES users(id)
);

-- Indeks untuk mempercepat query dashboard & filter
CREATE INDEX IF NOT EXISTS idx_complaints_status ON complaints(status);
CREATE INDEX IF NOT EXISTS idx_complaints_handling ON complaints(handling_type);
CREATE INDEX IF NOT EXISTS idx_complaints_reporter_role ON complaints(reporter_role);
CREATE INDEX IF NOT EXISTS idx_complaints_room_id ON complaints(room_id);
CREATE INDEX IF NOT EXISTS idx_complaints_created_at ON complaints(created_at);
CREATE INDEX IF NOT EXISTS idx_complaints_resolved_at ON complaints(resolved_at);
CREATE INDEX IF NOT EXISTS idx_complaint_logs_complaint_id ON complaint_logs(complaint_id);
