
BEGIN;

CREATE TABLE IF NOT EXISTS public."user" (
    id              bigserial PRIMARY KEY,
    created_at      timestamptz,
    updated_at      timestamptz,
    deleted_at      timestamptz,
    email           varchar(255) NOT NULL CONSTRAINT uni_user_email UNIQUE,
    username        varchar(255) NOT NULL CONSTRAINT uni_user_username UNIQUE,
    hashed_password varchar(255) NOT NULL,
    role            varchar(255) NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_user_deleted_at ON public."user" (deleted_at);

CREATE TABLE IF NOT EXISTS public."refreshToken" (
    token_id   bigserial PRIMARY KEY,
    user_id    bigint NOT NULL,
    token      varchar(512) NOT NULL CONSTRAINT "uni_refreshToken_token" UNIQUE,
    ip_address varchar(45) NOT NULL,
    created_at timestamptz NOT NULL,
    expired_at timestamptz NOT NULL,
    is_revoked boolean NOT NULL DEFAULT false,

    CONSTRAINT "fk_refreshToken_user" FOREIGN KEY (user_id)
        REFERENCES public."user" (id) ON UPDATE CASCADE ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS "idx_refreshToken_user_id" ON public."refreshToken" (user_id);
CREATE INDEX IF NOT EXISTS idx_revoked ON public."refreshToken" (is_revoked);

COMMIT;
