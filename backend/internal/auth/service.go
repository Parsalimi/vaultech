package auth

import (
	"context"
	"strings"
	"time"
)

type Delivery interface {
	SendActivation(context.Context, string, string) error
	SendPasswordReset(context.Context, string, string) error
	SendEmailVerification(context.Context, string, string) error
}

type NullDelivery struct{}

func (NullDelivery) SendActivation(context.Context, string, string) error        { return nil }
func (NullDelivery) SendPasswordReset(context.Context, string, string) error     { return nil }
func (NullDelivery) SendEmailVerification(context.Context, string, string) error { return nil }

type Service struct {
	store     Store
	config    SecurityConfig
	throttler *Throttler
	delivery  Delivery
}

func NewService(store Store, config SecurityConfig, throttler *Throttler, delivery Delivery) *Service {
	if config.Clock == nil {
		config.Clock = RealClock{}
	}
	if throttler == nil {
		throttler = NewThrottler()
	}
	if delivery == nil {
		delivery = NullDelivery{}
	}
	return &Service{store: store, config: config, throttler: throttler, delivery: delivery}
}

type LoginResult struct {
	Account      Account
	SessionToken string
	CSRFToken    string
}

func (s *Service) Login(ctx context.Context, identifier, password, remoteIP, userAgent string) (LoginResult, error) {
	normalized := NormalizeIdentifier(identifier)
	now := s.config.Clock.Now()
	key := "login:" + normalized + ":" + remoteIP
	if !s.throttler.Allow(key, now, 5, 15*time.Minute) {
		return LoginResult{}, ErrThrottled
	}

	account, err := s.store.FindAccountByIdentifier(ctx, normalized)
	if err != nil || !account.CanLogin() || !ComparePassword(account.PasswordHash, password) {
		return LoginResult{}, ErrInvalidCredentials
	}
	s.throttler.Reset(key)

	token, err := NewToken()
	if err != nil {
		return LoginResult{}, err
	}
	csrfToken, err := NewToken()
	if err != nil {
		return LoginResult{}, err
	}
	session := Session{
		UserID:         account.ID,
		TokenHash:      HashToken(token),
		CSRFTokenHash:  HashToken(csrfToken),
		CreatedAt:      now,
		LastSeenAt:     now,
		IdleExpiresAt:  now.Add(s.config.SessionIdleTTL),
		AbsoluteExpiry: now.Add(s.config.SessionAbsoluteTTL),
	}
	if err := s.store.CreateSession(ctx, session); err != nil {
		return LoginResult{}, err
	}
	return LoginResult{Account: account, SessionToken: token, CSRFToken: csrfToken}, nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (Account, Session, error) {
	session, err := s.store.FindSession(ctx, HashToken(token))
	if err != nil {
		return Account{}, Session{}, ErrUnauthorized
	}
	now := s.config.Clock.Now()
	if !session.Valid(now) {
		return Account{}, Session{}, ErrUnauthorized
	}
	account, err := s.store.FindAccountByID(ctx, session.UserID)
	if err != nil || !account.CanLogin() {
		return Account{}, Session{}, ErrUnauthorized
	}
	newExpiry := now.Add(s.config.SessionIdleTTL)
	if newExpiry.After(session.AbsoluteExpiry) {
		newExpiry = session.AbsoluteExpiry
	}
	session.LastSeenAt = now
	session.IdleExpiresAt = newExpiry
	if err := s.store.TouchSession(ctx, session.ID, session); err != nil {
		return Account{}, Session{}, ErrUnauthorized
	}
	return account, session, nil
}

func (s *Service) Logout(ctx context.Context, session Session) error {
	return s.store.RevokeSession(ctx, session.ID)
}

func (s *Service) ChangePassword(ctx context.Context, account Account, session Session, current, next string) error {
	if !ComparePassword(account.PasswordHash, current) {
		return ErrInvalidCredentials
	}
	if err := ValidatePassword(next, account.Username, account.Email, s.config); err != nil {
		return err
	}
	hash, err := HashPassword(next, s.config)
	if err != nil {
		return err
	}
	if err := s.store.UpdatePassword(ctx, account.ID, hash); err != nil {
		return err
	}
	return s.store.RevokeOtherSessions(ctx, account.ID, session.ID)
}

func (s *Service) ChangeEmail(ctx context.Context, account Account, email string) error {
	normalized := NormalizeIdentifier(email)
	if normalized == "" || normalized == account.EmailNorm {
		return ErrDuplicate
	}
	if err := s.store.UpdateEmail(ctx, account.ID, email, normalized); err != nil {
		return err
	}
	token, err := NewToken()
	if err != nil {
		return err
	}
	now := s.config.Clock.Now()
	if err := s.store.CreateEmailVerificationToken(ctx, account.ID, normalized, HashToken(token), now.Add(s.config.ActivationTTL)); err != nil {
		return err
	}
	return s.delivery.SendEmailVerification(ctx, email, token)
}

func (s *Service) VerifyEmail(ctx context.Context, token, email string) error {
	if token == "" || email == "" {
		return ErrTokenInvalid
	}
	if _, err := s.store.ConsumeEmailVerificationToken(ctx, HashToken(token), s.config.Clock.Now(), NormalizeIdentifier(email)); err != nil {
		return ErrTokenInvalid
	}
	return nil
}

func (s *Service) UpdateStatus(ctx context.Context, actor Account, userID int64, status Status, reason string) error {
	if actor.Role != RoleAdmin || actor.Status != StatusActive {
		return ErrForbidden
	}
	if status != StatusPending && status != StatusActive && status != StatusSuspended && status != StatusDeactivated {
		return ErrForbidden
	}
	target, err := s.store.FindAccountByID(ctx, userID)
	if err != nil {
		return err
	}
	if target.Status == StatusPending && status == StatusActive {
		return ErrForbidden
	}
	if err := s.store.UpdateStatus(ctx, userID, status); err != nil {
		return err
	}
	if status == StatusSuspended || status == StatusDeactivated {
		if err := s.store.RevokeAllSessions(ctx, userID); err != nil {
			return err
		}
	}
	return s.store.WriteAudit(ctx, actor.ID, userID, "account_status_changed", reason)
}

func (s *Service) CurrentUser(ctx context.Context, account Account) (Me, error) {
	me := Me{PublicUser: account.Public()}
	switch account.Role {
	case RoleStudent:
		profile, err := s.store.GetStudentProfile(ctx, account.ID)
		if err != nil {
			return Me{}, err
		}
		me.StudentProfile = &profile
	case RoleProfessor:
		profile, err := s.store.GetProfessorProfile(ctx, account.ID)
		if err != nil {
			return Me{}, err
		}
		me.ProfessorProfile = &profile
	}
	return me, nil
}

func (s *Service) ListAccounts(ctx context.Context, actor Account, query string, status Status) ([]Account, error) {
	if actor.Role != RoleAdmin || actor.Status != StatusActive {
		return nil, ErrForbidden
	}
	return s.store.ListAccounts(ctx, query, status)
}

func (s *Service) RequestPasswordReset(ctx context.Context, identifier, remoteIP string) error {
	normalized := NormalizeIdentifier(identifier)
	now := s.config.Clock.Now()
	key := "reset:" + normalized + ":" + remoteIP
	if !s.throttler.Allow(key, now, 3, time.Hour) {
		return ErrThrottled
	}
	account, err := s.store.FindAccountByIdentifier(ctx, normalized)
	if err != nil || account.EmailVerifiedAt == nil || account.Status != StatusActive {
		return nil
	}
	token, err := NewToken()
	if err != nil {
		return err
	}
	if err := s.store.CreatePasswordResetToken(ctx, account.ID, HashToken(token), now.Add(s.config.ResetTTL)); err != nil {
		return err
	}
	return s.delivery.SendPasswordReset(ctx, account.Email, token)
}

func (s *Service) ResetPassword(ctx context.Context, token, password string) error {
	if len(token) == 0 {
		return ErrTokenInvalid
	}
	now := s.config.Clock.Now()
	userID, err := s.store.ConsumePasswordResetToken(ctx, HashToken(token), now)
	if err != nil {
		return ErrTokenInvalid
	}
	account, err := s.store.FindAccountByID(ctx, userID)
	if err != nil {
		return ErrTokenInvalid
	}
	if err := ValidatePassword(password, account.Username, account.Email, s.config); err != nil {
		return err
	}
	hash, err := HashPassword(password, s.config)
	if err != nil {
		return err
	}
	if err := s.store.UpdatePassword(ctx, userID, hash); err != nil {
		return err
	}
	return s.store.RevokeAllSessions(ctx, userID)
}

func (s *Service) Activate(ctx context.Context, token, email, password, remoteIP string) error {
	if token == "" || email == "" {
		return ErrTokenInvalid
	}
	if !s.throttler.Allow("activation:"+remoteIP, s.config.Clock.Now(), 3, time.Hour) {
		return ErrThrottled
	}
	account, err := s.store.FindAccountByIdentifier(ctx, NormalizeIdentifier(email))
	if err != nil || account.Status != StatusPending {
		return ErrTokenInvalid
	}
	if err := ValidatePassword(password, account.Username, account.Email, s.config); err != nil {
		return err
	}
	hash, err := HashPassword(password, s.config)
	if err != nil {
		return err
	}
	_, err = s.store.ConsumeActivationToken(ctx, HashToken(token), s.config.Clock.Now(), account.EmailNorm, hash)
	if err != nil {
		return ErrTokenInvalid
	}
	return nil
}

func (s *Service) CreatePendingAccount(ctx context.Context, actor Account, account NewAccount) (Account, error) {
	if actor.Role != RoleAdmin || actor.Status != StatusActive {
		return Account{}, ErrForbidden
	}
	account.UsernameNorm = NormalizeIdentifier(account.Username)
	account.EmailNorm = NormalizeIdentifier(account.Email)
	if account.Role != RoleStudent && account.Role != RoleProfessor {
		return Account{}, ErrForbidden
	}
	if strings.TrimSpace(account.Username) == "" || strings.TrimSpace(account.Email) == "" {
		return Account{}, ErrInvalidCredentials
	}
	created, err := s.store.CreatePendingAccount(ctx, account)
	if err != nil {
		return Account{}, err
	}
	token, err := NewToken()
	if err != nil {
		return Account{}, err
	}
	now := s.config.Clock.Now()
	if err := s.store.CreateActivationToken(ctx, created.ID, created.EmailNorm, HashToken(token), now.Add(s.config.ActivationTTL)); err != nil {
		return Account{}, err
	}
	if err := s.delivery.SendActivation(ctx, created.Email, token); err != nil {
		return Account{}, err
	}
	return created, nil
}
