-- Tahap 1 Direct Page Navigation: dense page anchors.
--
-- Satu generation menyimpan satu snapshot anchor untuk satu konteks
-- (sort, order, filter, dan page size). Hanya satu generation berstatus
-- 'active' per konteks; unique partial index di bawah menjaganya.
CREATE TABLE page_anchor_generations (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    sort VARCHAR(16) NOT NULL,
    "order" VARCHAR(4) NOT NULL,
    filter_category VARCHAR(32) NOT NULL DEFAULT '',
    filter_status VARCHAR(16) NOT NULL DEFAULT '',
    filter_query VARCHAR(100) NOT NULL DEFAULT '',
    page_limit INTEGER NOT NULL,
    state VARCHAR(16) NOT NULL DEFAULT 'building',
    record_count BIGINT NOT NULL DEFAULT 0,
    anchor_count BIGINT NOT NULL DEFAULT 0,
    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ,
    activated_at TIMESTAMPTZ,
    retired_at TIMESTAMPTZ,
    CONSTRAINT page_anchor_generations_sort_valid
        CHECK (sort IN ('created_at', 'amount')),
    CONSTRAINT page_anchor_generations_order_valid
        CHECK ("order" IN ('asc', 'desc')),
    CONSTRAINT page_anchor_generations_filter_category_valid
        CHECK (filter_category IN (
            '', 'electronics', 'fashion', 'home', 'books',
            'sports', 'toys', 'food', 'health'
        )),
    CONSTRAINT page_anchor_generations_filter_status_valid
        CHECK (filter_status IN ('', 'active', 'inactive', 'pending')),
    CONSTRAINT page_anchor_generations_page_limit_valid
        CHECK (page_limit BETWEEN 1 AND 100),
    CONSTRAINT page_anchor_generations_state_valid
        CHECK (state IN ('building', 'active', 'retired', 'failed')),
    CONSTRAINT page_anchor_generations_counts_valid
        CHECK (record_count >= 0 AND anchor_count >= 0)
);

CREATE UNIQUE INDEX page_anchor_generations_active_context_uidx
    ON page_anchor_generations (
        sort, "order", filter_category, filter_status, filter_query, page_limit
    )
    WHERE state = 'active';

-- page_number 1 tidak memerlukan anchor. Anchor halaman N (N >= 2)
-- menyimpan cursor v2 dari record terakhir halaman N-1.
CREATE TABLE page_anchors (
    generation_id BIGINT NOT NULL
        REFERENCES page_anchor_generations (id) ON DELETE CASCADE,
    page_number INTEGER NOT NULL,
    cursor TEXT NOT NULL,
    PRIMARY KEY (generation_id, page_number),
    CONSTRAINT page_anchors_page_number_valid CHECK (page_number >= 2),
    CONSTRAINT page_anchors_cursor_valid
        CHECK (char_length(cursor) BETWEEN 1 AND 512)
);
