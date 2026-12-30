-- +goose Up
CREATE TABLE branches (
    id UUID PRIMARY KEY,
    slug VARCHAR(80) NOT NULL UNIQUE,
    name VARCHAR(160) NOT NULL,
    timezone VARCHAR(64) NOT NULL DEFAULT 'Asia/Jakarta',
    currency CHAR(3) NOT NULL DEFAULT 'IDR',
    address TEXT NOT NULL,
    phone VARCHAR(40),
    opening_hours JSONB NOT NULL,
    menu_revision BIGINT NOT NULL DEFAULT 1,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_branches_currency
        CHECK (currency = 'IDR'),

    CONSTRAINT chk_branches_menu_revision
        CHECK (menu_revision >= 1)
);

-- +goose Down
DROP TABLE branches;