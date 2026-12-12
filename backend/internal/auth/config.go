package auth

import "time"

type Clock interface {
	Now() time.Time
}

type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now().UTC() }

type SecurityConfig struct {
	BcryptCost         int
	MinPasswordLength  int
	MaxPasswordLength  int
	ActivationTTL      time.Duration
	ResetTTL           time.Duration
	SessionIdleTTL     time.Duration
	SessionAbsoluteTTL time.Duration
	SecureCookies      bool
	SessionCookieName  string
	CSRFCookieName     string
	Clock              Clock
}

func DefaultSecurityConfig(secureCookies bool) SecurityConfig {
	return SecurityConfig{
		BcryptCost:         12,
		MinPasswordLength:  12,
		MaxPasswordLength:  128,
		ActivationTTL:      24 * time.Hour,
		ResetTTL:           time.Hour,
		SessionIdleTTL:     30 * time.Minute,
		SessionAbsoluteTTL: 24 * time.Hour,
		SecureCookies:      secureCookies,
		SessionCookieName:  "vaultech_session",
		CSRFCookieName:     "vaultech_csrf",
		Clock:              RealClock{},
	}
}
