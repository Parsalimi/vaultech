package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct{ pool *pgxpool.Pool }

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore { return &PostgresStore{pool: pool} }

func (s *PostgresStore) FindAccountByIdentifier(ctx context.Context, identifier string) (Account, error) {
	return s.findAccount(ctx, `WHERE username_normalized = $1 OR email_normalized = $1`, identifier)
}

func (s *PostgresStore) FindAccountByID(ctx context.Context, id int64) (Account, error) {
	return s.findAccount(ctx, `WHERE id = $1`, id)
}

func (s *PostgresStore) findAccount(ctx context.Context, where string, arg any) (Account, error) {
	var account Account
	var role, status string
	err := s.pool.QueryRow(ctx, `
		SELECT id, username, username_normalized, email, email_normalized,
		       COALESCE(password_hash, ''), role, status, email_verified_at
		FROM users `+where, arg).Scan(
		&account.ID, &account.Username, &account.UsernameNorm, &account.Email, &account.EmailNorm,
		&account.PasswordHash, &role, &status, &account.EmailVerifiedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrUnauthorized
	}
	if err != nil {
		return Account{}, err
	}
	account.Role = Role(role)
	account.Status = Status(status)
	return account, nil
}

func (s *PostgresStore) CreateSession(ctx context.Context, session Session) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO sessions
		(user_id, token_hash, csrf_token_hash, created_at, last_seen_at, idle_expires_at, absolute_expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		session.UserID, session.TokenHash, session.CSRFTokenHash, session.CreatedAt,
		session.LastSeenAt, session.IdleExpiresAt, session.AbsoluteExpiry)
	return err
}

func (s *PostgresStore) FindSession(ctx context.Context, tokenHash []byte) (Session, error) {
	var session Session
	err := s.pool.QueryRow(ctx, `
		SELECT id, user_id, token_hash, csrf_token_hash, created_at, last_seen_at,
		       idle_expires_at, absolute_expires_at, revoked_at
		FROM sessions WHERE token_hash = $1`, tokenHash).Scan(
		&session.ID, &session.UserID, &session.TokenHash, &session.CSRFTokenHash,
		&session.CreatedAt, &session.LastSeenAt, &session.IdleExpiresAt, &session.AbsoluteExpiry, &session.RevokedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrUnauthorized
	}
	return session, err
}

func (s *PostgresStore) TouchSession(ctx context.Context, id int64, session Session) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE sessions SET last_seen_at = $2, idle_expires_at = $3
		WHERE id = $1 AND revoked_at IS NULL`, id, session.LastSeenAt, session.IdleExpiresAt)
	return err
}

func (s *PostgresStore) RevokeSession(ctx context.Context, id int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE sessions SET revoked_at = NOW() WHERE id = $1 AND revoked_at IS NULL`, id)
	return err
}

func (s *PostgresStore) RevokeOtherSessions(ctx context.Context, userID, currentID int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE sessions SET revoked_at = NOW() WHERE user_id = $1 AND id <> $2 AND revoked_at IS NULL`, userID, currentID)
	return err
}

func (s *PostgresStore) RevokeAllSessions(ctx context.Context, userID int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE sessions SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, userID)
	return err
}

func (s *PostgresStore) UpdatePassword(ctx context.Context, userID int64, hash string) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, userID, hash)
	return err
}

func (s *PostgresStore) CreatePasswordResetToken(ctx context.Context, userID int64, hash []byte, expires time.Time) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO password_reset_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`, userID, hash, expires)
	return err
}

func (s *PostgresStore) ConsumePasswordResetToken(ctx context.Context, hash []byte, now time.Time) (int64, error) {
	var userID int64
	err := s.pool.QueryRow(ctx, `
		UPDATE password_reset_tokens SET used_at = $2
		WHERE token_hash = $1 AND used_at IS NULL AND expires_at > $2
		RETURNING user_id`, hash, now).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrTokenInvalid
	}
	return userID, err
}

func (s *PostgresStore) CreateActivationToken(ctx context.Context, userID int64, email string, hash []byte, expires time.Time) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO activation_tokens (user_id, email_normalized, token_hash, expires_at) VALUES ($1, $2, $3, $4)`, userID, email, hash, expires)
	return err
}

func (s *PostgresStore) ConsumeActivationToken(ctx context.Context, hash []byte, now time.Time, email, passwordHash string) (int64, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	var userID int64
	err = tx.QueryRow(ctx, `
		UPDATE activation_tokens SET used_at = $2
		WHERE token_hash = $1 AND email_normalized = $3 AND used_at IS NULL AND expires_at > $2
		RETURNING user_id`, hash, now, email).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrTokenInvalid
	}
	if err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $3, email_verified_at = $2, status = 'active', updated_at = $2 WHERE id = $1`, userID, now, passwordHash); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return userID, nil
}

func (s *PostgresStore) CreatePendingAccount(ctx context.Context, account NewAccount) (Account, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Account{}, err
	}
	defer tx.Rollback(ctx)
	var result Account
	err = tx.QueryRow(ctx, `
		INSERT INTO users (username, username_normalized, email, email_normalized, role)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, username, username_normalized, email, email_normalized, role, status`,
		account.Username, account.UsernameNorm, account.Email, account.EmailNorm, account.Role).
		Scan(&result.ID, &result.Username, &result.UsernameNorm, &result.Email, &result.EmailNorm, &result.Role, &result.Status)
	if isUniqueViolation(err) {
		return Account{}, ErrDuplicate
	}
	if err != nil {
		return Account{}, err
	}
	if account.StudentProfile != nil {
		p := account.StudentProfile
		_, err = tx.Exec(ctx, `INSERT INTO student_profiles (user_id, full_name, picture_url, student_code, university_id, department_id, degree_level_id, major_id, cohort_id) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, result.ID, p.FullName, p.PictureURL, p.StudentCode, p.UniversityID, p.DepartmentID, p.DegreeLevelID, p.MajorID, p.CohortID)
	}
	if account.ProfessorProfile != nil && err == nil {
		p := account.ProfessorProfile
		_, err = tx.Exec(ctx, `INSERT INTO professor_profiles (user_id, full_name, picture_url, academic_rank, bio, university_id, department_id) VALUES ($1,$2,$3,$4,$5,$6,$7)`, result.ID, p.FullName, p.PictureURL, p.AcademicRank, p.Bio, p.UniversityID, p.DepartmentID)
	}
	if err != nil {
		return Account{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Account{}, err
	}
	return result, nil
}

func (s *PostgresStore) BootstrapAdmin(ctx context.Context, account NewAccount) (Account, error) {
	var result Account
	err := s.pool.QueryRow(ctx, `
		INSERT INTO users (username, username_normalized, email, email_normalized, password_hash, role, status, email_verified_at)
		SELECT $1, $2, $3, $4, $5, 'admin', 'active', NOW()
		WHERE NOT EXISTS (SELECT 1 FROM users WHERE role = 'admin')
		RETURNING id, username, username_normalized, email, email_normalized, password_hash, role, status, email_verified_at`,
		account.Username, account.UsernameNorm, account.Email, account.EmailNorm, account.PasswordHash).
		Scan(&result.ID, &result.Username, &result.UsernameNorm, &result.Email, &result.EmailNorm, &result.PasswordHash, &result.Role, &result.Status, &result.EmailVerifiedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrAlreadyUsed
	}
	if isUniqueViolation(err) {
		return Account{}, ErrDuplicate
	}
	return result, err
}

func (s *PostgresStore) CreateEmailVerificationToken(ctx context.Context, userID int64, email string, hash []byte, expires time.Time) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO email_verification_tokens (user_id, email_normalized, token_hash, expires_at) VALUES ($1, $2, $3, $4)`, userID, email, hash, expires)
	return err
}

func (s *PostgresStore) ConsumeEmailVerificationToken(ctx context.Context, hash []byte, now time.Time, email string) (int64, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	var userID int64
	err = tx.QueryRow(ctx, `
		UPDATE email_verification_tokens SET used_at = $2
		WHERE token_hash = $1 AND email_normalized = $3 AND used_at IS NULL AND expires_at > $2
		RETURNING user_id`, hash, now, email).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrTokenInvalid
	}
	if err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET email_verified_at = $2, updated_at = $2 WHERE id = $1`, userID, now); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return userID, nil
}

func (s *PostgresStore) UpdateEmail(ctx context.Context, userID int64, email, normalized string) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET email = $2, email_normalized = $3, email_verified_at = NULL, updated_at = NOW() WHERE id = $1`, userID, email, normalized)
	if isUniqueViolation(err) {
		return ErrDuplicate
	}
	return err
}

func (s *PostgresStore) UpdateStatus(ctx context.Context, userID int64, status Status) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET status = $2, deactivated_at = CASE WHEN $2 = 'deactivated' THEN NOW() ELSE deactivated_at END, updated_at = NOW() WHERE id = $1`, userID, status)
	return err
}

func (s *PostgresStore) WriteAudit(ctx context.Context, actorID, subjectID int64, action, reason string) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO auth_audit_log (actor_user_id, subject_user_id, action, reason) VALUES ($1, $2, $3, $4)`, actorID, subjectID, action, reason)
	return err
}

func (s *PostgresStore) GetStudentProfile(ctx context.Context, userID int64) (StudentProfile, error) {
	var profile StudentProfile
	err := s.pool.QueryRow(ctx, `SELECT full_name, picture_url, student_code, university_id, department_id, degree_level_id, major_id, cohort_id FROM student_profiles WHERE user_id = $1`, userID).Scan(&profile.FullName, &profile.PictureURL, &profile.StudentCode, &profile.UniversityID, &profile.DepartmentID, &profile.DegreeLevelID, &profile.MajorID, &profile.CohortID)
	return profile, err
}

func (s *PostgresStore) GetProfessorProfile(ctx context.Context, userID int64) (ProfessorProfile, error) {
	var profile ProfessorProfile
	err := s.pool.QueryRow(ctx, `SELECT full_name, picture_url, academic_rank, bio, university_id, department_id FROM professor_profiles WHERE user_id = $1`, userID).Scan(&profile.FullName, &profile.PictureURL, &profile.AcademicRank, &profile.Bio, &profile.UniversityID, &profile.DepartmentID)
	return profile, err
}

func (s *PostgresStore) ListAccounts(ctx context.Context, query string, status Status) ([]Account, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, username, username_normalized, email, email_normalized,
		       COALESCE(password_hash, ''), role, status, email_verified_at
		FROM users
		WHERE ($1 = '' OR username_normalized LIKE '%' || $1 || '%' OR email_normalized LIKE '%' || $1 || '%')
		  AND ($2 = '' OR status = $2)
		ORDER BY created_at DESC, id DESC`, NormalizeIdentifier(query), status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	accounts := make([]Account, 0)
	for rows.Next() {
		var account Account
		var role, accountStatus string
		if err := rows.Scan(&account.ID, &account.Username, &account.UsernameNorm, &account.Email, &account.EmailNorm, &account.PasswordHash, &role, &accountStatus, &account.EmailVerifiedAt); err != nil {
			return nil, err
		}
		account.Role, account.Status = Role(role), Status(accountStatus)
		accounts = append(accounts, account)
	}
	return accounts, rows.Err()
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
