-- +goose Up

CREATE TABLE staff_users (
    id UUID PRIMARY KEY,
    email VARCHAR(254) NOT NULL UNIQUE,
    display_name VARCHAR(120) NOT NULL,
    password_hash TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_staff_email_normalized
        CHECK (email = LOWER(TRIM(email)))
);

CREATE TABLE staff_memberships (
    id UUID PRIMARY KEY,
    branch_id UUID NOT NULL,
    staff_user_id UUID NOT NULL,
    role VARCHAR(20) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_membership_branch
        FOREIGN KEY (branch_id)
        REFERENCES branches(id)
        ON DELETE RESTRICT,

    CONSTRAINT fk_membership_staff
        FOREIGN KEY (staff_user_id)
        REFERENCES staff_users(id)
        ON DELETE RESTRICT,

    CONSTRAINT uq_staff_branch
        UNIQUE (branch_id, staff_user_id),

    CONSTRAINT chk_staff_role
        CHECK (role IN (
            'ADMIN',
            'CASHIER',
            'WAITER',
            'KITCHEN'
        ))
);

CREATE TABLE staff_sessions (
    id UUID PRIMARY KEY,
    staff_user_id UUID NOT NULL,
    token_hash CHAR(64) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,

    CONSTRAINT fk_session_staff
        FOREIGN KEY (staff_user_id)
        REFERENCES staff_users(id)
        ON DELETE RESTRICT,

    CONSTRAINT chk_session_expiry
        CHECK (expires_at > created_at)
);

CREATE INDEX idx_staff_memberships_user
    ON staff_memberships(staff_user_id);

CREATE INDEX idx_staff_sessions_user
    ON staff_sessions(staff_user_id);

CREATE INDEX idx_staff_sessions_expiry
    ON staff_sessions(expires_at);

-- +goose Down

DROP TABLE staff_sessions;
DROP TABLE staff_memberships;
DROP TABLE staff_users;