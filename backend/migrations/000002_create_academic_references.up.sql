ALTER TABLE universities
    ADD COLUMN IF NOT EXISTS active BOOLEAN NOT NULL DEFAULT TRUE;

CREATE TABLE departments (
    id BIGSERIAL PRIMARY KEY,
    university_id BIGINT NOT NULL REFERENCES universities (id) ON DELETE CASCADE,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    UNIQUE (university_id, code)
);

CREATE TABLE degree_levels (
    id BIGSERIAL PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL UNIQUE,
    active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE majors (
    id BIGSERIAL PRIMARY KEY,
    department_id BIGINT NOT NULL REFERENCES departments (id) ON DELETE RESTRICT,
    degree_level_id BIGINT NOT NULL REFERENCES degree_levels (id) ON DELETE RESTRICT,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    UNIQUE (department_id, code)
);

CREATE TABLE cohorts (
    id BIGSERIAL PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    entry_year INTEGER NOT NULL CHECK (entry_year BETWEEN 1900 AND 3000),
    active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE INDEX departments_university_id_idx ON departments (university_id);
CREATE INDEX majors_department_id_idx ON majors (department_id);
CREATE INDEX majors_degree_level_id_idx ON majors (degree_level_id);
