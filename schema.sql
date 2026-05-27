-- Database: announce_tka_gra
-- Cara inisialisasi (pertama kali): mysql -u root -p < schema.sql
-- PERINGATAN: Jalankan hanya sekali saat inisialisasi awal!


CREATE TABLE IF NOT EXISTS admins (
    id INT AUTO_INCREMENT PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS students (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nisn VARCHAR(20) UNIQUE NOT NULL,
    nis VARCHAR(20) NOT NULL,
    name VARCHAR(100) NOT NULL,
    password_hash VARCHAR(255) NULL,
    is_first_login BOOLEAN DEFAULT TRUE,
    gender ENUM('L','P') NOT NULL DEFAULT 'L',
    birth_place VARCHAR(100) NOT NULL,
    birth_date DATE NOT NULL,
    certificate_link VARCHAR(255) DEFAULT NULL,
    score_literasi DECIMAL(5,2) NULL DEFAULT NULL,
    score_numerasi DECIMAL(5,2) NULL DEFAULT NULL,
    is_verified BOOLEAN DEFAULT FALSE,
    verified_at TIMESTAMP NULL,
    graduation_status INT DEFAULT 0, -- 0: Belum Diketahui/Pending, 1: Lulus, 2: Tidak Lulus
    graduated_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS settings (
    id INT AUTO_INCREMENT PRIMARY KEY,
    key_name VARCHAR(50) UNIQUE NOT NULL,
    value TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- Insert default settings
INSERT INTO settings (key_name, value) VALUES 
('countdown_time', '2026-06-01 10:00:00')
ON DUPLICATE KEY UPDATE value = '2026-06-01 10:00:00';

INSERT INTO settings (key_name, value) VALUES 
('twibbon_image_path', '/static/uploads/twibbon_template.png')
ON DUPLICATE KEY UPDATE value = '/static/uploads/twibbon_template.png';

-- Migration: Tambah kolom gender jika belum ada (jalankan sekali pada database yang sudah ada)
ALTER TABLE students ADD COLUMN IF NOT EXISTS gender ENUM('L','P') NOT NULL DEFAULT 'L' AFTER name;

-- Migration: Tambah kolom nilai TKA jika belum ada
ALTER TABLE students ADD COLUMN IF NOT EXISTS score_literasi DECIMAL(5,2) NULL DEFAULT NULL AFTER certificate_link;
ALTER TABLE students ADD COLUMN IF NOT EXISTS score_numerasi DECIMAL(5,2) NULL DEFAULT NULL AFTER score_literasi;

-- Migration: Hapus kolom class dan address (tidak digunakan lagi)
ALTER TABLE students DROP COLUMN IF EXISTS class;
ALTER TABLE students DROP COLUMN IF EXISTS address;

-- Migration: Tambah kolom password_hash dan is_first_login
ALTER TABLE students ADD COLUMN IF NOT EXISTS password_hash VARCHAR(255) NULL AFTER name;
ALTER TABLE students ADD COLUMN IF NOT EXISTS is_first_login BOOLEAN DEFAULT TRUE AFTER password_hash;

