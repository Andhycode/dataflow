CREATE UNIQUE INDEX records_code_uidx
    ON records (code);

CREATE INDEX records_created_at_id_idx
    ON records (created_at DESC, id DESC);

CREATE INDEX records_amount_id_idx
    ON records (amount DESC, id DESC);

CREATE INDEX records_category_created_at_id_idx
    ON records (category, created_at DESC, id DESC);

CREATE INDEX records_status_created_at_id_idx
    ON records (status, created_at DESC, id DESC);

CREATE INDEX records_category_status_created_at_id_idx
    ON records (category, status, created_at DESC, id DESC);

CREATE INDEX records_name_trgm_idx
    ON records USING gin (name gin_trgm_ops);
