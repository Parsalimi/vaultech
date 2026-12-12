package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"vaultech/internal/httpapi"
)

type contextKey string

const (
	accountContextKey contextKey = "auth-account"
	sessionContextKey contextKey = "auth-session"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) Router() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/auth/login":
			if r.Method != http.MethodPost {
				w.Header().Set("Allow", http.MethodPost)
				httpapi.WriteError(w, httpapi.ErrMethodNotAllowed)
				return
			}
			h.sameOrigin(http.HandlerFunc(h.login)).ServeHTTP(w, r)
		case "/api/v1/auth/logout":
			h.sameOrigin(h.requireSession(http.HandlerFunc(h.logout))).ServeHTTP(w, r)
		case "/api/v1/auth/activate":
			h.sameOrigin(http.HandlerFunc(h.activate)).ServeHTTP(w, r)
		case "/api/v1/auth/reset-request":
			h.sameOrigin(http.HandlerFunc(h.resetRequest)).ServeHTTP(w, r)
		case "/api/v1/auth/reset":
			h.sameOrigin(http.HandlerFunc(h.reset)).ServeHTTP(w, r)
		case "/api/v1/auth/password":
			h.sameOrigin(h.requireSession(http.HandlerFunc(h.changePassword))).ServeHTTP(w, r)
		case "/api/v1/auth/email":
			h.sameOrigin(h.requireSession(http.HandlerFunc(h.changeEmail))).ServeHTTP(w, r)
		case "/api/v1/auth/verify-email":
			h.sameOrigin(http.HandlerFunc(h.verifyEmail)).ServeHTTP(w, r)
		case "/api/v1/auth/me":
			h.requireSession(http.HandlerFunc(h.me)).ServeHTTP(w, r)
		case "/api/v1/admin/accounts":
			if r.Method == http.MethodGet {
				h.requireSession(h.requireAdmin(http.HandlerFunc(h.listAccounts))).ServeHTTP(w, r)
				return
			}
			h.sameOrigin(h.requireSession(h.requireAdmin(http.HandlerFunc(h.createAccount)))).ServeHTTP(w, r)
		case "/api/v1/admin/accounts/status":
			h.sameOriginPatch(h.requireSession(h.requireAdmin(http.HandlerFunc(h.updateStatus)))).ServeHTTP(w, r)
		default:
			httpapi.WriteError(w, httpapi.ErrNotFound)
		}
	})
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var request loginRequest
	if err := httpapi.DecodeJSON(w, r, &request); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	result, err := h.service.Login(r.Context(), request.Username, request.Password, remoteIP(r), r.UserAgent())
	if err != nil {
		writeAuthError(w, err)
		return
	}
	setAuthCookies(w, h.service.config, result.SessionToken, result.CSRFToken)
	httpapi.WriteJSON(w, http.StatusOK, result.Account.Public())
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	account, _ := accountFromContext(r.Context())
	me, err := h.service.CurrentUser(r.Context(), account)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, me)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	_, session := accountFromContext(r.Context())
	if err := h.service.Logout(r.Context(), session); err != nil {
		writeAuthError(w, err)
		return
	}
	expireAuthCookies(w, h.service.config)
	httpapi.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type activationRequest struct {
	Token    string `json:"token"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) activate(w http.ResponseWriter, r *http.Request) {
	var request activationRequest
	if err := httpapi.DecodeJSON(w, r, &request); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if err := h.service.Activate(r.Context(), request.Token, request.Email, request.Password, remoteIP(r)); err != nil {
		writeAuthError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]string{"status": "activated"})
}

type resetRequest struct {
	Identifier string `json:"identifier"`
}

func (h *Handler) resetRequest(w http.ResponseWriter, r *http.Request) {
	var request resetRequest
	if err := httpapi.DecodeJSON(w, r, &request); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if err := h.service.RequestPasswordReset(r.Context(), request.Identifier, remoteIP(r)); err != nil {
		writeAuthError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusAccepted, map[string]string{"status": "if eligible, instructions were sent"})
}

type resetPasswordRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

func (h *Handler) reset(w http.ResponseWriter, r *http.Request) {
	var request resetPasswordRequest
	if err := httpapi.DecodeJSON(w, r, &request); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if err := h.service.ResetPassword(r.Context(), request.Token, request.Password); err != nil {
		writeAuthError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]string{"status": "password reset"})
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (h *Handler) changePassword(w http.ResponseWriter, r *http.Request) {
	var request changePasswordRequest
	if err := httpapi.DecodeJSON(w, r, &request); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	account, session := accountFromContext(r.Context())
	if err := h.service.ChangePassword(r.Context(), account, session, request.CurrentPassword, request.NewPassword); err != nil {
		writeAuthError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]string{"status": "password changed"})
}

type changeEmailRequest struct {
	Email string `json:"email"`
}

func (h *Handler) changeEmail(w http.ResponseWriter, r *http.Request) {
	var request changeEmailRequest
	if err := httpapi.DecodeJSON(w, r, &request); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	account, _ := accountFromContext(r.Context())
	if err := h.service.ChangeEmail(r.Context(), account, request.Email); err != nil {
		writeAuthError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusAccepted, map[string]string{"status": "verification required"})
}

type verifyEmailRequest struct {
	Token string `json:"token"`
	Email string `json:"email"`
}

func (h *Handler) verifyEmail(w http.ResponseWriter, r *http.Request) {
	var request verifyEmailRequest
	if err := httpapi.DecodeJSON(w, r, &request); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if err := h.service.VerifyEmail(r.Context(), request.Token, request.Email); err != nil {
		writeAuthError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]string{"status": "email verified"})
}

type createAccountRequest struct {
	Username      string  `json:"username"`
	Email         string  `json:"email"`
	Role          Role    `json:"role"`
	FullName      string  `json:"full_name"`
	PictureURL    *string `json:"picture_url"`
	StudentCode   string  `json:"student_code"`
	UniversityID  int64   `json:"university_id"`
	DepartmentID  int64   `json:"department_id"`
	DegreeLevelID int64   `json:"degree_level_id"`
	MajorID       int64   `json:"major_id"`
	CohortID      int64   `json:"cohort_id"`
	AcademicRank  *string `json:"academic_rank"`
	Bio           *string `json:"bio"`
}

func (h *Handler) createAccount(w http.ResponseWriter, r *http.Request) {
	var request createAccountRequest
	if err := httpapi.DecodeJSON(w, r, &request); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	actor, _ := accountFromContext(r.Context())
	account := NewAccount{Username: request.Username, Email: request.Email, Role: request.Role}
	if request.Role == RoleStudent {
		account.StudentProfile = &StudentProfile{FullName: request.FullName, PictureURL: request.PictureURL, StudentCode: request.StudentCode, UniversityID: request.UniversityID, DepartmentID: request.DepartmentID, DegreeLevelID: request.DegreeLevelID, MajorID: request.MajorID, CohortID: request.CohortID}
	} else if request.Role == RoleProfessor {
		account.ProfessorProfile = &ProfessorProfile{FullName: request.FullName, PictureURL: request.PictureURL, AcademicRank: request.AcademicRank, Bio: request.Bio, UniversityID: request.UniversityID, DepartmentID: request.DepartmentID}
	}
	created, err := h.service.CreatePendingAccount(r.Context(), actor, account)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, created.Public())
}

type updateStatusRequest struct {
	UserID int64  `json:"user_id"`
	Status Status `json:"status"`
	Reason string `json:"reason"`
}

func (h *Handler) updateStatus(w http.ResponseWriter, r *http.Request) {
	var request updateStatusRequest
	if err := httpapi.DecodeJSON(w, r, &request); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	actor, _ := accountFromContext(r.Context())
	if err := h.service.UpdateStatus(r.Context(), actor, request.UserID, request.Status, request.Reason); err != nil {
		writeAuthError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *Handler) listAccounts(w http.ResponseWriter, r *http.Request) {
	actor, _ := accountFromContext(r.Context())
	accounts, err := h.service.ListAccounts(r.Context(), actor, r.URL.Query().Get("q"), Status(r.URL.Query().Get("status")))
	if err != nil {
		writeAuthError(w, err)
		return
	}
	response := make([]PublicUser, 0, len(accounts))
	for _, account := range accounts {
		response = append(response, account.Public())
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"data": response})
}

func (h *Handler) requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(h.service.config.SessionCookieName)
		if err != nil || cookie.Value == "" {
			httpapi.WriteError(w, httpapi.ErrUnauthorized)
			return
		}
		account, session, err := h.service.Authenticate(r.Context(), cookie.Value)
		if err != nil {
			httpapi.WriteError(w, httpapi.ErrUnauthorized)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !validCSRF(r, h.service.config, session) {
			httpapi.WriteError(w, httpapi.ErrForbidden)
			return
		}
		ctx := context.WithValue(r.Context(), accountContextKey, account)
		ctx = context.WithValue(ctx, sessionContextKey, session)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (h *Handler) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		account, _ := accountFromContext(r.Context())
		if account.Role != RoleAdmin {
			httpapi.WriteError(w, httpapi.ErrForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) sameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			httpapi.WriteError(w, httpapi.ErrMethodNotAllowed)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !sameOrigin(r) {
			httpapi.WriteError(w, httpapi.ErrForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) sameOriginPatch(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			w.Header().Set("Allow", http.MethodPatch)
			httpapi.WriteError(w, httpapi.ErrMethodNotAllowed)
			return
		}
		if !sameOrigin(r) {
			httpapi.WriteError(w, httpapi.ErrForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	return strings.EqualFold(origin, "http://"+r.Host) || strings.EqualFold(origin, "https://"+r.Host)
}

func validCSRF(r *http.Request, cfg SecurityConfig, session Session) bool {
	cookie, err := r.Cookie(cfg.CSRFCookieName)
	if err != nil || cookie.Value == "" {
		return false
	}
	header := r.Header.Get("X-CSRF-Token")
	return header != "" && subtle.ConstantTimeCompare(HashToken(cookie.Value), session.CSRFTokenHash) == 1 && subtle.ConstantTimeCompare([]byte(header), []byte(cookie.Value)) == 1
}

func accountFromContext(ctx context.Context) (Account, Session) {
	account, _ := ctx.Value(accountContextKey).(Account)
	session, _ := ctx.Value(sessionContextKey).(Session)
	return account, session
}

func setAuthCookies(w http.ResponseWriter, cfg SecurityConfig, sessionToken, csrfToken string) {
	base := cookieBase(cfg)
	base.Name, base.Value, base.HttpOnly = cfg.SessionCookieName, sessionToken, true
	http.SetCookie(w, &base)
	base.Name, base.Value, base.HttpOnly = cfg.CSRFCookieName, csrfToken, false
	http.SetCookie(w, &base)
}

func expireAuthCookies(w http.ResponseWriter, cfg SecurityConfig) {
	base := cookieBase(cfg)
	base.MaxAge = -1
	base.Expires = time.Unix(1, 0).UTC()
	for _, name := range []string{cfg.SessionCookieName, cfg.CSRFCookieName} {
		base.Name, base.Value, base.HttpOnly = name, "", name == cfg.SessionCookieName
		http.SetCookie(w, &base)
	}
}

func cookieBase(cfg SecurityConfig) http.Cookie {
	return http.Cookie{Path: "/", Secure: cfg.SecureCookies, HttpOnly: true, SameSite: http.SameSiteLaxMode}
}

func remoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func writeAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidCredentials), errors.Is(err, ErrUnauthorized), errors.Is(err, ErrTokenInvalid):
		httpapi.WriteError(w, httpapi.ErrUnauthorized)
	case errors.Is(err, ErrThrottled):
		httpapi.WriteError(w, httpapi.ErrRateLimited)
	case errors.Is(err, ErrForbidden):
		httpapi.WriteError(w, httpapi.ErrForbidden)
	case errors.Is(err, ErrInvalidPassword):
		httpapi.WriteError(w, httpapi.ErrUnprocessable)
	case errors.Is(err, ErrDuplicate):
		httpapi.WriteError(w, httpapi.ErrConflict)
	default:
		httpapi.WriteError(w, err)
	}
}
