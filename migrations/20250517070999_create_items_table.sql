-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS files (
     id         SERIAL PRIMARY KEY,
     user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    size       BIGINT NOT NULL CHECK (size >= 0),
    sha256     BYTEA,
    content    BYTEA,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );

CREATE TABLE IF NOT EXISTS items (
     id         SERIAL PRIMARY KEY,
     user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type       varchar(255) NOT NULL,
    title      TEXT NOT NULL,
    meta       JSONB NOT NULL DEFAULT '{}'::jsonb,
    data       JSONB,
    file_id    INT,
    revision   BIGINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT items_file_fk
    FOREIGN KEY (file_id) REFERENCES files(id) ON DELETE CASCADE,

    CONSTRAINT items_binary_ck CHECK (
(type = 'binary' AND file_id IS NOT NULL)
    OR
(type <> 'binary' AND file_id IS NULL)
    )
    );

CREATE INDEX IF NOT EXISTS idx_items_user_type_updated
    ON items(user_id, type, updated_at DESC);

CREATE INDEX IF NOT EXISTS idx_items_user_revision
    ON items(user_id, revision);

CREATE INDEX IF NOT EXISTS idx_items_user_notdeleted
    ON items(user_id)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_files_user_created
    ON files(user_id, created_at DESC);

-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_items_user_notdeleted;
DROP INDEX IF EXISTS idx_items_user_revision;
DROP INDEX IF EXISTS idx_items_user_type_updated;
DROP INDEX IF EXISTS idx_files_user_created;

DROP TABLE IF EXISTS items;
DROP TABLE IF EXISTS files;

-- +goose StatementEnd
