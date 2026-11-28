-- Deskripsi paket versi bahasa Inggris.
--
-- Kolom ini menampung varian bahasa Inggris dari kolom `description` dan
-- ditampilkan pada halaman landing versi /en (pricing bilingual). Bila kosong,
-- halaman Inggris memakai deskripsi bawaan agar tidak pernah kosong.
ALTER TABLE plans
    ADD COLUMN IF NOT EXISTS description_en text NOT NULL DEFAULT '';
