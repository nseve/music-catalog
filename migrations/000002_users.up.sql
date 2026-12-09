CREATE TABLE mc.users (
    id                  SERIAL          PRIMARY KEY,
    username            VARCHAR(255)    NOT NULL UNIQUE,
    email               VARCHAR(255)    NOT NULL UNIQUE,
    password_hash       VARCHAR(255)    NOT NULL,
    role                VARCHAR(50)     NOT NULL DEFAULT 'customer',

    CONSTRAINT users_role_check CHECK (role IN ('customer', 'moderator', 'admin'))
);