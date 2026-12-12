ALTER TABLE departments
    ADD CONSTRAINT departments_id_university_id_key UNIQUE (id, university_id);

ALTER TABLE majors
    ADD CONSTRAINT majors_id_department_degree_key UNIQUE (id, department_id, degree_level_id);

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    username TEXT NOT NULL,
    username_normalized TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL,
    email_normalized TEXT NOT NULL UNIQUE,
    password_hash TEXT,
    role TEXT NOT NULL CHECK (role IN ('student', 'professor', 'admin')),
    status TEXT NOT NULL DEFAULT 'pending_activation' CHECK (status IN ('pending_activation', 'active', 'suspended', 'deactivated')),
    email_verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deactivated_at TIMESTAMPTZ
);

CREATE TABLE student_profiles (
    user_id BIGINT PRIMARY KEY REFERENCES users (id) ON DELETE RESTRICT,
    full_name TEXT NOT NULL,
    picture_url TEXT,
    student_code TEXT NOT NULL UNIQUE,
    university_id BIGINT NOT NULL REFERENCES universities (id) ON DELETE RESTRICT,
    department_id BIGINT NOT NULL,
    degree_level_id BIGINT NOT NULL REFERENCES degree_levels (id) ON DELETE RESTRICT,
    major_id BIGINT NOT NULL,
    cohort_id BIGINT NOT NULL REFERENCES cohorts (id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (department_id, university_id) REFERENCES departments (id, university_id) ON DELETE RESTRICT,
    FOREIGN KEY (major_id, department_id, degree_level_id) REFERENCES majors (id, department_id, degree_level_id) ON DELETE RESTRICT
);

CREATE TABLE professor_profiles (
    user_id BIGINT PRIMARY KEY REFERENCES users (id) ON DELETE RESTRICT,
    full_name TEXT NOT NULL,
    picture_url TEXT,
    academic_rank TEXT,
    bio TEXT,
    university_id BIGINT NOT NULL REFERENCES universities (id) ON DELETE RESTRICT,
    department_id BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (department_id, university_id) REFERENCES departments (id, university_id) ON DELETE RESTRICT
);

CREATE TABLE teaching_assistant_assignments (
    id BIGSERIAL PRIMARY KEY,
    student_user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    assignment_key TEXT NOT NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (student_user_id, assignment_key)
);

CREATE TABLE sessions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    token_hash BYTEA NOT NULL UNIQUE,
    csrf_token_hash BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    last_seen_at TIMESTAMPTZ NOT NULL,
    idle_expires_at TIMESTAMPTZ NOT NULL,
    absolute_expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    user_agent TEXT,
    remote_ip INET
);

CREATE TABLE activation_tokens (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    email_normalized TEXT NOT NULL,
    token_hash BYTEA NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ
);

CREATE TABLE password_reset_tokens (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    token_hash BYTEA NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ
);

CREATE TABLE auth_audit_log (
    id BIGSERIAL PRIMARY KEY,
    actor_user_id BIGINT REFERENCES users (id) ON DELETE RESTRICT,
    subject_user_id BIGINT REFERENCES users (id) ON DELETE RESTRICT,
    action TEXT NOT NULL,
    reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX sessions_user_id_idx ON sessions (user_id);
CREATE INDEX sessions_expiry_idx ON sessions (idle_expires_at, absolute_expires_at);
CREATE INDEX activation_tokens_user_id_idx ON activation_tokens (user_id);
CREATE INDEX password_reset_tokens_user_id_idx ON password_reset_tokens (user_id);
CREATE INDEX auth_audit_log_subject_idx ON auth_audit_log (subject_user_id, created_at DESC);
