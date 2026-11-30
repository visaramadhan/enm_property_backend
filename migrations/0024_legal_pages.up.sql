-- Tabel halaman legal publik (Agreement, Disclaimer, Privacy Policy) yang
-- isinya dapat diedit dari dashboard admin menu "Landing Page".
--
-- `content_html` menyimpan versi aktif (HTML sederhana yang sudah dibersihkan),
-- sedangkan `default_content_html` menyimpan salinan awal untuk fitur
-- "Kembalikan ke Default". Kolom `*_en` menyimpan varian bahasa Inggris.
-- Isi awal (seed) ditulis oleh aplikasi saat startup (lihat
-- database.SeedLegalPages) agar satu sumber teks dipakai baik pada mode
-- in-memory maupun PostgreSQL.
CREATE TABLE IF NOT EXISTS legal_pages (
    slug                    text        PRIMARY KEY,
    title                   text        NOT NULL DEFAULT '',
    content_html            text        NOT NULL DEFAULT '',
    default_content_html    text        NOT NULL DEFAULT '',
    title_en                text        NOT NULL DEFAULT '',
    content_html_en         text        NOT NULL DEFAULT '',
    default_content_html_en text        NOT NULL DEFAULT '',
    updated_by              text        NOT NULL DEFAULT '',
    updated_at              timestamptz NOT NULL DEFAULT now()
);
