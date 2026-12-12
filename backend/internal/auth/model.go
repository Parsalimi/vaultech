package auth

import "time"

type Role string

const (
	RoleStudent   Role = "student"
	RoleProfessor Role = "professor"
	RoleAdmin     Role = "admin"
)

type Status string

const (
	StatusPending     Status = "pending_activation"
	StatusActive      Status = "active"
	StatusSuspended   Status = "suspended"
	StatusDeactivated Status = "deactivated"
)

type Account struct {
	ID              int64
	Username        string
	UsernameNorm    string
	Email           string
	EmailNorm       string
	PasswordHash    string
	Role            Role
	Status          Status
	EmailVerifiedAt *time.Time
}

func (a Account) CanLogin() bool {
	return a.Status == StatusActive && a.EmailVerifiedAt != nil && a.PasswordHash != ""
}

type Session struct {
	ID             int64
	UserID         int64
	TokenHash      []byte
	CSRFTokenHash  []byte
	CreatedAt      time.Time
	LastSeenAt     time.Time
	IdleExpiresAt  time.Time
	AbsoluteExpiry time.Time
	RevokedAt      *time.Time
}

func (s Session) Valid(now time.Time) bool {
	return s.RevokedAt == nil && now.Before(s.IdleExpiresAt) && now.Before(s.AbsoluteExpiry)
}

type PublicUser struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Role     Role   `json:"role"`
	Status   Status `json:"status"`
	Email    string `json:"email"`
}

type Me struct {
	PublicUser
	StudentProfile   *StudentProfile   `json:"student_profile,omitempty"`
	ProfessorProfile *ProfessorProfile `json:"professor_profile,omitempty"`
}

func (a Account) Public() PublicUser {
	return PublicUser{ID: a.ID, Username: a.Username, Role: a.Role, Status: a.Status, Email: a.Email}
}
