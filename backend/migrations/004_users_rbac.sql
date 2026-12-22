-- Stage 14: RBAC role per user. User lama otomatis menjadi viewer.
ALTER TABLE users
    ADD COLUMN role VARCHAR(16) NOT NULL DEFAULT 'viewer',
    ADD CONSTRAINT users_role_valid CHECK (role IN ('admin', 'operator', 'viewer'));
