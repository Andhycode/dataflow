-- Rollback manual untuk 005_page_anchors.sql. Runner migrasi hanya menerapkan
-- migrasi up; jalankan file ini dengan psql lalu hapus catatan migrasi 005
-- dari schema_migrations (lihat dokumentasi) bila ingin menerapkan ulang.
DROP TABLE IF EXISTS page_anchors;
DROP TABLE IF EXISTS page_anchor_generations;
