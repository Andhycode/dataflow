-- Rollback manual untuk 006_record_crud_anchor_dirty.sql.
-- Runner migrasi hanya menerapkan migrasi up; jalankan file ini dengan psql lalu
-- hapus catatan migrasi 006 dari schema_migrations bila ingin menerapkan ulang.
ALTER TABLE page_anchor_generations DROP COLUMN dirty;
