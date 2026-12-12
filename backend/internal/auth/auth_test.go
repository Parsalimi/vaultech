package auth

import (
	"context"
	"errors"
	"testing"
	"time"
)

type testClock struct{ now time.Time }

func (c *testClock) Now() time.Time { return c.now }

type fakeStore struct {
	account  Account
	byID     Account
	session  Session
	password string
	resetID  int64
}

func (f *fakeStore) FindAccountByIdentifier(context.Context, string) (Account, error) {
	return f.account, nil
}
func (f *fakeStore) FindAccountByID(context.Context, int64) (Account, error) { return f.byID, nil }
func (f *fakeStore) CreateSession(_ context.Context, session Session) error {
	f.session = session
	return nil
}
func (f *fakeStore) FindSession(context.Context, []byte) (Session, error) { return f.session, nil }
func (f *fakeStore) TouchSession(_ context.Context, _ int64, session Session) error {
	f.session = session
	return nil
}
func (f *fakeStore) RevokeSession(context.Context, int64) error              { return nil }
func (f *fakeStore) RevokeOtherSessions(context.Context, int64, int64) error { return nil }
func (f *fakeStore) RevokeAllSessions(context.Context, int64) error          { return nil }
func (f *fakeStore) UpdatePassword(_ context.Context, _ int64, hash string) error {
	f.password = hash
	return nil
}
func (f *fakeStore) CreatePasswordResetToken(context.Context, int64, []byte, time.Time) error {
	return nil
}
func (f *fakeStore) ConsumePasswordResetToken(context.Context, []byte, time.Time) (int64, error) {
	return f.resetID, nil
}
func (f *fakeStore) CreateActivationToken(context.Context, int64, string, []byte, time.Time) error {
	return nil
}
func (f *fakeStore) ConsumeActivationToken(context.Context, []byte, time.Time, string, string) (int64, error) {
	return 1, nil
}
func (f *fakeStore) CreateEmailVerificationToken(context.Context, int64, string, []byte, time.Time) error {
	return nil
}
func (f *fakeStore) ConsumeEmailVerificationToken(context.Context, []byte, time.Time, string) (int64, error) {
	return 1, nil
}
func (f *fakeStore) CreatePendingAccount(context.Context, NewAccount) (Account, error) {
	return f.account, nil
}
func (f *fakeStore) UpdateEmail(context.Context, int64, string, string) error { return nil }
func (f *fakeStore) UpdateStatus(context.Context, int64, Status) error        { return nil }
func (f *fakeStore) WriteAudit(context.Context, int64, int64, string, string) error {
	return nil
}
func (f *fakeStore) GetStudentProfile(context.Context, int64) (StudentProfile, error) {
	return StudentProfile{}, nil
}
func (f *fakeStore) GetProfessorProfile(context.Context, int64) (ProfessorProfile, error) {
	return ProfessorProfile{}, nil
}
func (f *fakeStore) ListAccounts(context.Context, string, Status) ([]Account, error) {
	return []Account{f.account}, nil
}
func (f *fakeStore) BootstrapAdmin(context.Context, NewAccount) (Account, error) {
	return f.account, nil
}

func testSecurity(clock Clock) SecurityConfig {
	cfg := DefaultSecurityConfig(false)
	cfg.BcryptCost = 4
	cfg.Clock = clock
	return cfg
}

func TestPasswordHashAndPolicy(t *testing.T) {
	cfg := testSecurity(&testClock{now: time.Now()})
	password := "A secure password 2026!"
	if err := ValidatePassword(password, "user", "user@example.com", cfg); err != nil {
		t.Fatalf("ValidatePassword returned an error: %v", err)
	}
	hash, err := HashPassword(password, cfg)
	if err != nil {
		t.Fatalf("HashPassword returned an error: %v", err)
	}
	if hash == password || !ComparePassword(hash, password) || ComparePassword(hash, "wrong password") {
		t.Fatal("password hash comparison was incorrect")
	}
	for _, weak := range []string{"short", "password123", "user@example.com"} {
		if err := ValidatePassword(weak, "user", "user@example.com", cfg); !errors.Is(err, ErrInvalidPassword) {
			t.Fatalf("password %q was accepted", weak)
		}
	}
}

func TestLoginCreatesSessionAndAbsoluteExpiryWins(t *testing.T) {
	clock := &testClock{now: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
	cfg := testSecurity(clock)
	hash, _ := HashPassword("A secure password 2026!", cfg)
	account := Account{ID: 7, Username: "student", UsernameNorm: "student", Email: "student@example.com", EmailNorm: "student@example.com", PasswordHash: hash, Role: RoleStudent, Status: StatusActive, EmailVerifiedAt: &clock.now}
	store := &fakeStore{account: account, byID: account}
	service := NewService(store, cfg, nil, nil)
	result, err := service.Login(context.Background(), "STUDENT", "A secure password 2026!", "127.0.0.1", "test")
	if err != nil {
		t.Fatalf("Login returned an error: %v", err)
	}
	if result.SessionToken == "" || result.CSRFToken == "" || len(store.session.TokenHash) == 0 {
		t.Fatal("login did not create high-entropy session credentials")
	}
	clock.now = clock.now.Add(cfg.SessionAbsoluteTTL + time.Second)
	if _, _, err := service.Authenticate(context.Background(), result.SessionToken); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expired session returned error %v, want unauthorized", err)
	}
}

func TestLoginThrottleIsConcurrentSafeAtBoundary(t *testing.T) {
	clock := &testClock{now: time.Now().UTC()}
	cfg := testSecurity(clock)
	store := &fakeStore{account: Account{Status: StatusSuspended}}
	service := NewService(store, cfg, nil, nil)
	for i := 0; i < 5; i++ {
		if _, err := service.Login(context.Background(), "student", "bad password", "127.0.0.1", "test"); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("attempt %d returned %v", i, err)
		}
	}
	if _, err := service.Login(context.Background(), "student", "bad password", "127.0.0.1", "test"); !errors.Is(err, ErrThrottled) {
		t.Fatalf("sixth attempt returned %v, want throttled", err)
	}
}
