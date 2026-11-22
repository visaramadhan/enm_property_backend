-- Data developer/sumber properti yang bersifat PRIVAT.
--
-- Kolom ini hanya ditampilkan pada dashboard mitra pemilik listing (dan admin)
-- serta sengaja tidak pernah disertakan pada respons endpoint katalog publik.
ALTER TABLE properties
    ADD COLUMN IF NOT EXISTS developer_name text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS pic_name       text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS pic_phone      text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS pic_address    text NOT NULL DEFAULT '';
