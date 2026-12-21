-- Mendukung filter category+status dengan sort amount (kedua arah; ASC memakai
-- backward scan). Ditambahkan berdasarkan EXPLAIN (ANALYZE, BUFFERS) Stage 9.1
-- pada 1,5 juta baris, termasuk kombinasi filter yang kosong.
CREATE INDEX records_category_status_amount_id_idx
    ON records (category, status, amount DESC, id DESC);
