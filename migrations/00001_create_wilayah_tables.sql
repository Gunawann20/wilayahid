-- +goose Up
CREATE TABLE IF NOT EXISTS provinces (
    id VARCHAR(16) PRIMARY KEY,
    code VARCHAR(16) NOT NULL,
    name VARCHAR(255) NOT NULL,
    aliases JSONB NOT NULL DEFAULT '[]',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    effective_from VARCHAR(10),
    effective_until VARCHAR(10)
);

CREATE INDEX IF NOT EXISTS idx_provinces_code ON provinces (code);
CREATE INDEX IF NOT EXISTS idx_provinces_name ON provinces (name);
CREATE INDEX IF NOT EXISTS idx_provinces_is_active ON provinces (is_active);

CREATE TABLE IF NOT EXISTS regencies (
    id VARCHAR(16) PRIMARY KEY,
    province_id VARCHAR(16) NOT NULL REFERENCES provinces(id),
    code VARCHAR(16) NOT NULL,
    name VARCHAR(255) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE INDEX IF NOT EXISTS idx_regencies_province_id ON regencies (province_id);
CREATE INDEX IF NOT EXISTS idx_regencies_code ON regencies (code);
CREATE INDEX IF NOT EXISTS idx_regencies_name ON regencies (name);
CREATE INDEX IF NOT EXISTS idx_regencies_is_active ON regencies (is_active);

CREATE TABLE IF NOT EXISTS districts (
    id VARCHAR(16) PRIMARY KEY,
    regency_id VARCHAR(16) NOT NULL REFERENCES regencies(id),
    code VARCHAR(16) NOT NULL,
    name VARCHAR(255) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE INDEX IF NOT EXISTS idx_districts_regency_id ON districts (regency_id);
CREATE INDEX IF NOT EXISTS idx_districts_code ON districts (code);
CREATE INDEX IF NOT EXISTS idx_districts_name ON districts (name);
CREATE INDEX IF NOT EXISTS idx_districts_is_active ON districts (is_active);

CREATE TABLE IF NOT EXISTS villages (
    id VARCHAR(16) PRIMARY KEY,
    district_id VARCHAR(16) NOT NULL REFERENCES districts(id),
    code VARCHAR(16) NOT NULL,
    name VARCHAR(255) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE INDEX IF NOT EXISTS idx_villages_district_id ON villages (district_id);
CREATE INDEX IF NOT EXISTS idx_villages_code ON villages (code);
CREATE INDEX IF NOT EXISTS idx_villages_name ON villages (name);
CREATE INDEX IF NOT EXISTS idx_villages_is_active ON villages (is_active);

-- +goose Down
DROP TABLE IF EXISTS villages;
DROP TABLE IF EXISTS districts;
DROP TABLE IF EXISTS regencies;
DROP TABLE IF EXISTS provinces;
