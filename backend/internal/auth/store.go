package auth

import (
	"context"
	"time"
)

type Store interface {
	FindAccountByIdentifier(context.Context, string) (Account, error)
	FindAccountByID(context.Context, int64) (Account, error)
	CreateSession(context.Context, Session) error
	FindSession(context.Context, []byte) (Session, error)
	TouchSession(context.Context, int64, Session) error
	RevokeSession(context.Context, int64) error
	RevokeOtherSessions(context.Context, int64, int64) error
	RevokeAllSessions(context.Context, int64) error
	UpdatePassword(context.Context, int64, string) error
	CreatePasswordResetToken(context.Context, int64, []byte, time.Time) error
	ConsumePasswordResetToken(context.Context, []byte, time.Time) (int64, error)
	CreateActivationToken(context.Context, int64, string, []byte, time.Time) error
	ConsumeActivationToken(context.Context, []byte, time.Time, string, string) (int64, error)
	CreateEmailVerificationToken(context.Context, int64, string, []byte, time.Time) error
	ConsumeEmailVerificationToken(context.Context, []byte, time.Time, string) (int64, error)
	CreatePendingAccount(context.Context, NewAccount) (Account, error)
	BootstrapAdmin(context.Context, NewAccount) (Account, error)
	UpdateEmail(context.Context, int64, string, string) error
	UpdateStatus(context.Context, int64, Status) error
	WriteAudit(context.Context, int64, int64, string, string) error
	GetStudentProfile(context.Context, int64) (StudentProfile, error)
	GetProfessorProfile(context.Context, int64) (ProfessorProfile, error)
	ListAccounts(context.Context, string, Status) ([]Account, error)
}

type NewAccount struct {
	Username         string
	UsernameNorm     string
	Email            string
	EmailNorm        string
	Role             Role
	PasswordHash     string
	StudentProfile   *StudentProfile
	ProfessorProfile *ProfessorProfile
}

type StudentProfile struct {
	FullName      string  `json:"full_name"`
	PictureURL    *string `json:"picture_url,omitempty"`
	StudentCode   string  `json:"student_code"`
	UniversityID  int64   `json:"university_id"`
	DepartmentID  int64   `json:"department_id"`
	DegreeLevelID int64   `json:"degree_level_id"`
	MajorID       int64   `json:"major_id"`
	CohortID      int64   `json:"cohort_id"`
}

type ProfessorProfile struct {
	FullName     string  `json:"full_name"`
	PictureURL   *string `json:"picture_url,omitempty"`
	AcademicRank *string `json:"academic_rank,omitempty"`
	Bio          *string `json:"bio,omitempty"`
	UniversityID int64   `json:"university_id"`
	DepartmentID int64   `json:"department_id"`
}
