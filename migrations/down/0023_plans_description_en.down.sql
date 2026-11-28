-- Rollback manual migrasi 0023 (deskripsi paket versi bahasa Inggris).
--
-- CATATAN PENTING:
-- Berkas ini SENGAJA diletakkan pada subfolder `down/` agar TIDAK ikut
-- di-embed oleh `//go:embed *.sql` pada migrations.go. Runner migrasi proyek
-- ini bersifat up-only dan mengeksekusi setiap berkas `*.sql` yang ter-embed,
-- sehingga berkas .down.sql tidak boleh berada langsung di folder migrations/.
--
-- Jalankan manual di VPS hanya bila benar-benar ingin membatalkan perubahan:
--   psql "$DATABASE_URL" -f 0023_plans_description_en.down.sql
ALTER TABLE plans
    DROP COLUMN IF EXISTS description_en;
