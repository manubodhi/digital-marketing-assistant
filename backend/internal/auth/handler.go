package auth

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/middleware"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/response"
)

const (
	maxAuthBodyBytes    = 64 << 10 // 64 KB
	refreshCookieName   = "dma_refresh_token"
	refreshCookiePath   = "/api/v1/auth"
	oauthStateCookie    = "dma_oauth_state"
	oauthStateCookiePath = "/api/v1/auth/oauth"
)

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"fullName"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"newPassword"`
}

type VerifyEmailRequest struct {
	Token string `json:"token"`
}

type TwoFactorCodeRequest struct {
	Code string `json:"code"`
}

type TwoFactorDisableRequest struct {
	Password string `json:"password"`
	Code     string `json:"code"`
}

type TwoFactorLoginRequest struct {
	ChallengeToken string `json:"challengeToken"`
	Code           string `json:"code"`
}

type OAuthStartRequest struct {
	Intent   string `json:"intent"`
	Redirect string `json:"redirect"`
}

type OAuthCallbackRequest struct {
	Code  string `json:"code"`
	State string `json:"state"`
}

type Handler struct {
	service      *Service
	cookieSecure bool
}

func NewHandler(service *Service, cookieSecure bool) *Handler {
	return &Handler{
		service:      service,
		cookieSecure: cookieSecure,
	}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodyBytes)

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse request body")
		return
	}

	session, err := h.service.Register(r.Context(), req.Email, req.Password, req.FullName, extractMetadata(r))
	if err != nil {
		switch {
		case errors.Is(err, ErrUserAlreadyExists):
			response.Error(w, http.StatusConflict, "USER_EXISTS", err.Error())
		case errors.Is(err, ErrFullNameRequired), errors.Is(err, ErrPasswordTooShort), errors.Is(err, ErrPasswordTooLong), errors.Is(err, ErrInvalidEmail):
			response.Error(w, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Registration failed")
		}
		return
	}

	h.setRefreshCookie(w, session.RawRefreshToken, session.RefreshExpiresAt)
	response.JSON(w, http.StatusCreated, session.Auth)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodyBytes)

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse request body")
		return
	}

	outcome, err := h.service.Login(r.Context(), req.Email, req.Password, extractMetadata(r))
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			response.Error(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Login failed")
		return
	}

	if outcome.MFARequired {
		response.JSON(w, http.StatusOK, map[string]interface{}{
			"mfaRequired":    true,
			"challengeToken": outcome.ChallengeToken,
		})
		return
	}

	h.setRefreshCookie(w, outcome.Session.RawRefreshToken, outcome.Session.RefreshExpiresAt)
	response.JSON(w, http.StatusOK, outcome.Session.Auth)
}

func (h *Handler) VerifyTwoFactorLogin(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodyBytes)

	var req TwoFactorLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse request body")
		return
	}

	session, err := h.service.VerifyTwoFactorLogin(r.Context(), req.ChallengeToken, req.Code, extractMetadata(r))
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidMFAChallenge):
			response.Error(w, http.StatusUnauthorized, "INVALID_MFA_CHALLENGE", err.Error())
		case errors.Is(err, ErrInvalidTOTPCode):
			response.Error(w, http.StatusUnauthorized, "INVALID_TOTP_CODE", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Two-factor verification failed")
		}
		return
	}

	h.setRefreshCookie(w, session.RawRefreshToken, session.RefreshExpiresAt)
	response.JSON(w, http.StatusOK, session.Auth)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(refreshCookieName)
	if err != nil || cookie.Value == "" {
		response.Error(w, http.StatusUnauthorized, "MISSING_REFRESH_TOKEN", "Refresh token cookie is required")
		return
	}

	session, err := h.service.RefreshSession(r.Context(), cookie.Value)
	if err != nil {
		h.clearRefreshCookie(w)
		switch {
		case errors.Is(err, ErrTokenReuseDetected):
			response.Error(w, http.StatusUnauthorized, "TOKEN_REVOKED_REUSE_DETECTED", "Session revoked due to token reuse")
		case errors.Is(err, ErrTokenInvalid):
			response.Error(w, http.StatusUnauthorized, "INVALID_REFRESH_TOKEN", "Refresh token is invalid or expired")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Token refresh failed")
		}
		return
	}

	h.setRefreshCookie(w, session.RawRefreshToken, session.RefreshExpiresAt)
	response.JSON(w, http.StatusOK, session.Auth)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(refreshCookieName); err == nil && cookie.Value != "" {
		_ = h.service.Logout(r.Context(), cookie.Value)
	}
	h.clearRefreshCookie(w)
	response.JSON(w, http.StatusOK, map[string]string{
		"message": "Logged out successfully",
	})
}

func (h *Handler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodyBytes)

	var req ForgotPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse request body")
		return
	}

	if err := h.service.ForgotPassword(r.Context(), req.Email); err != nil {
		if errors.Is(err, ErrInvalidEmail) {
			response.Error(w, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to process password reset request")
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{
		"message": "If an account exists with that email, a password reset link has been sent.",
	})
}

func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodyBytes)

	var req ResetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse request body")
		return
	}

	if err := h.service.ResetPassword(r.Context(), req.Token, req.NewPassword); err != nil {
		switch {
		case errors.Is(err, ErrVerificationTokenInvalid):
			response.Error(w, http.StatusBadRequest, "INVALID_RESET_TOKEN", err.Error())
		case errors.Is(err, ErrPasswordTooShort), errors.Is(err, ErrPasswordTooLong):
			response.Error(w, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Password reset failed")
		}
		return
	}

	h.clearRefreshCookie(w)
	response.JSON(w, http.StatusOK, map[string]string{
		"message": "Password has been reset successfully. Please sign in again.",
	})
}

func (h *Handler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodyBytes)

	var req VerifyEmailRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse request body")
		return
	}

	if err := h.service.VerifyEmail(r.Context(), req.Token); err != nil {
		if errors.Is(err, ErrVerificationTokenInvalid) {
			response.Error(w, http.StatusBadRequest, "INVALID_VERIFICATION_TOKEN", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Email verification failed")
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{
		"message": "Email verified successfully",
	})
}

func (h *Handler) ResendVerification(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	if err := h.service.ResendVerification(r.Context(), userID); err != nil {
		if errors.Is(err, ErrAlreadyVerified) {
			response.Error(w, http.StatusBadRequest, "ALREADY_VERIFIED", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to resend verification email")
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{
		"message": "Verification email sent",
	})
}

func (h *Handler) GetTwoFactorStatus(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	status, err := h.service.GetTwoFactorStatus(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to inspect two-factor status")
		return
	}

	response.JSON(w, http.StatusOK, status)
}

func (h *Handler) SetupTwoFactor(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	setup, err := h.service.SetupTwoFactor(r.Context(), userID)
	if err != nil {
		if errors.Is(err, ErrTOTPAlreadyEnabled) {
			response.Error(w, http.StatusConflict, "TOTP_ALREADY_ENABLED", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to initialize two-factor setup")
		return
	}

	response.JSON(w, http.StatusOK, setup)
}

func (h *Handler) EnableTwoFactor(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodyBytes)
	var req TwoFactorCodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse request body")
		return
	}

	res, err := h.service.EnableTwoFactor(r.Context(), userID, req.Code)
	if err != nil {
		switch {
		case errors.Is(err, ErrTOTPAlreadyEnabled):
			response.Error(w, http.StatusConflict, "TOTP_ALREADY_ENABLED", err.Error())
		case errors.Is(err, ErrTOTPNotSetup):
			response.Error(w, http.StatusBadRequest, "TOTP_NOT_SETUP", err.Error())
		case errors.Is(err, ErrInvalidTOTPCode):
			response.Error(w, http.StatusBadRequest, "INVALID_TOTP_CODE", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to enable two-factor authentication")
		}
		return
	}

	response.JSON(w, http.StatusOK, res)
}

func (h *Handler) DisableTwoFactor(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodyBytes)
	var req TwoFactorDisableRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse request body")
		return
	}

	if err := h.service.DisableTwoFactor(r.Context(), userID, req.Password, req.Code); err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			response.Error(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid password")
		case errors.Is(err, ErrTOTPNotEnabled):
			response.Error(w, http.StatusBadRequest, "TOTP_NOT_ENABLED", err.Error())
		case errors.Is(err, ErrInvalidTOTPCode):
			response.Error(w, http.StatusBadRequest, "INVALID_TOTP_CODE", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to disable two-factor authentication")
		}
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{
		"message": "Two-factor authentication has been disabled",
	})
}

func (h *Handler) RegenerateBackupCodes(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodyBytes)
	var req TwoFactorCodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse request body")
		return
	}

	res, err := h.service.RegenerateBackupCodes(r.Context(), userID, req.Code)
	if err != nil {
		switch {
		case errors.Is(err, ErrTOTPNotEnabled):
			response.Error(w, http.StatusBadRequest, "TOTP_NOT_ENABLED", err.Error())
		case errors.Is(err, ErrInvalidTOTPCode):
			response.Error(w, http.StatusBadRequest, "INVALID_TOTP_CODE", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to regenerate backup codes")
		}
		return
	}

	response.JSON(w, http.StatusOK, res)
}

func (h *Handler) ListOAuthProviders(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, http.StatusOK, h.service.ListOAuthProviders())
}

func (h *Handler) StartOAuth(w http.ResponseWriter, r *http.Request) {
	provider := chi.URLParam(r, "provider")

	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodyBytes)
	var req OAuthStartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse request body")
		return
	}

	callerID, hasAuth := middleware.GetUserID(r.Context())
	if req.Intent == "link" && !hasAuth {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required to link an account")
		return
	}

	res, err := h.service.StartOAuth(provider, req.Intent, callerID, req.Redirect)
	if err != nil {
		switch {
		case errors.Is(err, ErrOAuthProviderNotFound):
			response.Error(w, http.StatusServiceUnavailable, "PROVIDER_NOT_CONFIGURED", err.Error())
		case errors.Is(err, ErrInvalidCredentials):
			response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		case errors.Is(err, ErrInvalidOAuthState):
			response.Error(w, http.StatusBadRequest, "INVALID_OAUTH_INTENT", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to initialize OAuth flow")
		}
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookie,
		Value:    res.EncryptedCookie,
		Path:     oauthStateCookiePath,
		MaxAge:   600,
		Expires:  time.Now().UTC().Add(10 * time.Minute),
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})

	response.JSON(w, http.StatusOK, res)
}

func (h *Handler) OAuthCallback(w http.ResponseWriter, r *http.Request) {
	provider := chi.URLParam(r, "provider")

	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodyBytes)
	var req OAuthCallbackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse request body")
		return
	}

	cookie, err := r.Cookie(oauthStateCookie)
	encryptedState := ""
	if err == nil {
		encryptedState = cookie.Value
	}
	// Always clear transient OAuth state cookie immediately
	h.clearOAuthStateCookie(w)

	callerID, _ := middleware.GetUserID(r.Context())
	if !hasValidCallerCheck(callerID) {
		callerID = uuid.Nil
	}

	outcome, err := h.service.CompleteOAuthCallback(
		r.Context(),
		provider,
		req.Code,
		req.State,
		encryptedState,
		callerID,
		extractMetadata(r),
	)
	if err != nil {
		switch {
		case errors.Is(err, ErrOAuthProviderNotFound):
			response.Error(w, http.StatusServiceUnavailable, "PROVIDER_NOT_CONFIGURED", err.Error())
		case errors.Is(err, ErrInvalidOAuthState):
			response.Error(w, http.StatusBadRequest, "INVALID_OAUTH_STATE", err.Error())
		case errors.Is(err, ErrOAuthExchangeFailed):
			response.Error(w, http.StatusUnauthorized, "OAUTH_EXCHANGE_FAILED", ErrOAuthExchangeFailed.Error())
		case errors.Is(err, ErrOAuthAccountLinkRequired):
			response.Error(w, http.StatusConflict, "ACCOUNT_EXISTS_LINK_REQUIRED", err.Error())
		case errors.Is(err, ErrIdentityAlreadyLinked):
			response.Error(w, http.StatusConflict, "IDENTITY_ALREADY_LINKED", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "OAuth authentication failed")
		}
		return
	}

	if outcome.Intent == "link" {
		response.JSON(w, http.StatusOK, outcome)
		return
	}

	if outcome.MFARequired {
		response.JSON(w, http.StatusOK, outcome)
		return
	}

	h.setRefreshCookie(w, outcome.Session.RawRefreshToken, outcome.Session.RefreshExpiresAt)
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"intent":       "login",
		"accessToken":  outcome.Session.Auth.AccessToken,
		"user":         outcome.Session.Auth.User,
		"safeRedirect": outcome.SafeRedirect,
	})
}

func (h *Handler) ListIdentities(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	res, err := h.service.ListUserIdentities(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load connected accounts")
		return
	}

	response.JSON(w, http.StatusOK, res)
}

func (h *Handler) UnlinkIdentity(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	provider := chi.URLParam(r, "provider")
	if err := h.service.UnlinkUserIdentity(r.Context(), userID, provider); err != nil {
		switch {
		case errors.Is(err, ErrCannotUnlinkLastAuthMethod):
			response.Error(w, http.StatusBadRequest, "CANNOT_UNLINK_LAST_AUTH_METHOD", err.Error())
		case errors.Is(err, ErrIdentityNotFound):
			response.Error(w, http.StatusNotFound, "IDENTITY_NOT_FOUND", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to unlink connected account")
		}
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{
		"message": "Connected account unlinked",
	})
}

func hasValidCallerCheck(id uuid.UUID) bool {
	return id != uuid.Nil
}

func (h *Handler) clearOAuthStateCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookie,
		Value:    "",
		Path:     oauthStateCookiePath,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0).UTC(),
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) setRefreshCookie(w http.ResponseWriter, rawToken string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    rawToken,
		Path:     refreshCookiePath,
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     refreshCookiePath,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0).UTC(),
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func extractMetadata(r *http.Request) SessionMetadata {
	ip := r.RemoteAddr
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		ip = host
	}
	return SessionMetadata{
		DeviceName: "Web Browser",
		IPAddress:  ip,
		UserAgent:  r.UserAgent(),
	}
}
