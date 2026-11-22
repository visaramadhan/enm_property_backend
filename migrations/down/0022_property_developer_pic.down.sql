-- Rollback manual migrasi 0022 (data Developer & PIC properti).
--
-- CATATAN PENTING:
-- Berkas ini SENGAJA diletakkan pada subfolder `down/` agar TIDAK ikut
-- di-embed oleh `//go:embed *.sql` pada migrations.go. Runner migrasi proyek
-- ini bersifat up-only dan mengeksekusi setiap berkas `*.sql` yang ter-embed,
-- sehingga berkas .down.sql tidak boleh berada langsung di folder migrations/.
--
-- Jalankan manual di VPS hanya bila benar-benar ingin membatalkan perubahan:
--   psql "$DATABASE_URL" -f 0022_property_developer_pic.down.sql
ALTER TABLE properties
    DROP COLUMN IF EXISTS developer_name,
    DROP COLUMN IF EXISTS pic_name,
    DROP COLUMN IF EXISTS pic_phone,
    DROP COLUMN IF EXISTS pic_address;
