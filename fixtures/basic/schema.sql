CREATE TABLE users (
                       id BIGSERIAL PRIMARY KEY,
                       name TEXT NOT NULL,
                       email TEXT UNIQUE,
                       active BOOLEAN DEFAULT true,
                       created_at TIMESTAMP NOT NULL DEFAULT NOW()
);