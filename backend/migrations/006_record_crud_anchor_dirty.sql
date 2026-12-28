-- Tahap 4 Records CRUD: tanda generation anchor yang layak rebuild setelah mutasi.
--
-- Kolom dirty menandai generation anchor aktif yang data dasarnya telah berubah
-- (create/delete/update field terkait pengurutan). Saat dirty = true, direct page
-- navigation untuk konteks tersebut gagal aman (503) daripada mengembalikan halaman
-- yang mungkin salah. Generation baru yang dipublikasikan oleh builder selalu mulai
-- dengan dirty = false.

ALTER TABLE page_anchor_generations ADD COLUMN dirty BOOLEAN NOT NULL DEFAULT FALSE;
