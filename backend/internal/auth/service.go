package auth

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/crypto"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/mailer"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/oauth"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/token"
)

const (
	TokenTypeEmailVerification = "EMAIL_VERIFICATION"
	TokenTypePasswordReset     = "PASSWORD_RESET"

	refreshTokenDuration      = 30 * 24 * time.Hour
	passwordResetDuration     = 15 * time.Minute
	emailVerificationDuration = 24 * time.Hour
)

var (
	ErrUserAlreadyExists        = errors.New("user with this email already exists")
	ErrInvalidCredentials       = errors.New("invalid email or password")
	ErrPasswordTooShort         = errors.New("password must be at least 8 characters long")
	ErrPasswordTooLong          = errors.New("password must not exceed 128 characters")
	ErrInvalidEmail             = errors.New("invalid email address")
	ErrFullNameRequired         = errors.New("full name is required")
	ErrTokenInvalid             = errors.New("refresh token is invalid or expired")
	ErrTokenReuseDetected       = errors.New("token reuse detected; session family revoked")
	ErrVerificationTokenInvalid = errors.New("verification or reset token is invalid or expired")
	ErrAlreadyVerified          = errors.New("email is already verified")
	ErrTOTPAlreadyEnabled       = errors.New("two-factor authentication is already enabled")
	ErrTOTPNotSetup             = errors.New("two-factor authentication has not been initialized")
	ErrTOTPNotEnabled           = errors.New("two-factor authentication is not enabled")
	ErrInvalidTOTPCode          = errors.New("invalid authenticator or backup code")
	ErrInvalidMFAChallenge      = errors.New("two-factor authentication session expired; please sign in again")
	ErrOAuthProviderNotFound    = errors.New("oauth provider is not configured or enabled")
	ErrInvalidOAuthState        = errors.New("oauth verification state is invalid or expired")
	ErrOAuthExchangeFailed      = errors.New("failed to authenticate with oauth provider")
	ErrOAuthAccountLinkRequired = errors.New("an account with this email already exists; please sign in and link from Account Security")
	ErrIdentityAlreadyLinked    = errors.New("this social account is already linked")
	ErrIdentityNotFound         = errors.New("connected account not found")
	ErrCannotUnlinkLastAuthMethod = errors.New("cannot unlink your only login method; set a password or link another account first")
)

const (
	totpIssuer      = "MarketingAI"
	backupCodeCount = 10
)

type UserDTO struct {
	ID              uuid.UUID `json:"id"`
	Email           string    `json:"email"`
	FullName        string    `json:"fullName"`
	IsEmailVerified bool      `json:"isEmailVerified"`
	TotpEnabled     bool      `json:"totpEnabled"`
}

type AuthResult struct {
	AccessToken string  `json:"accessToken"`
	User        UserDTO `json:"user"`
}

type SessionResult struct {
	Auth             AuthResult
	RawRefreshToken  string
	RefreshExpiresAt time.Time
}

type LoginOutcome struct {
	MFARequired    bool
	ChallengeToken string
	Session        *SessionResult
}

type TOTPSetupDTO struct {
	Secret     string `json:"secret"`
	OTPAuthURL string `json:"otpauthUrl"`
}

type TOTPStatusDTO struct {
	Enabled              bool  `json:"enabled"`
	BackupCodesRemaining int64 `json:"backupCodesRemaining"`
}

type BackupCodesDTO struct {
	Enabled     bool     `json:"enabled"`
	BackupCodes []string `json:"backupCodes"`
}

type OAuthStartResult struct {
	AuthURL         string `json:"authUrl"`
	Provider        string `json:"provider"`
	Mode            string `json:"mode"`
	EncryptedCookie string `json:"-"`
}

type OAuthCallbackOutcome struct {
	Intent         string         `json:"intent"`
	LinkedProvider string         `json:"linkedProvider,omitempty"`
	SafeRedirect   string         `json:"safeRedirect,omitempty"`
	MFARequired    bool           `json:"mfaRequired,omitempty"`
	ChallengeToken string         `json:"challengeToken,omitempty"`
	Session        *SessionResult `json:"-"`
}

type UserIdentityDTO struct {
	ID            uuid.UUID `json:"id"`
	Provider      string    `json:"provider"`
	ProviderEmail string    `json:"providerEmail"`
	CreatedAt     string    `json:"createdAt"`
}

type UserIdentitiesDTO struct {
	HasPassword bool              `json:"hasPassword"`
	Identities  []UserIdentityDTO `json:"identities"`
}

type SessionMetadata struct {
	DeviceName string
	IPAddress  string
	UserAgent  string
}

type Repository interface {
	CreateUser(ctx context.Context, id uuid.UUID, email, passwordHash, fullName string) (*db.User, error)
	GetUserByEmail(ctx context.Context, email string) (*db.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*db.User, error)

	CreateRefreshSession(ctx context.Context, familyID, tokenID, userID uuid.UUID, tokenHash string, meta SessionMetadata, expiresAt time.Time) error
	GetRefreshTokenWithFamilyByHash(ctx context.Context, tokenHash string) (*db.GetRefreshTokenWithFamilyByHashRow, error)
	RotateRefreshToken(ctx context.Context, consumedTokenID, newTokenID, familyID, userID uuid.UUID, newTokenHash string, expiresAt time.Time) error
	RevokeTokenFamily(ctx context.Context, familyID uuid.UUID) error

	IssueVerificationToken(ctx context.Context, tokenID, userID uuid.UUID, tokenHash, tokenType string, expiresAt time.Time) error
	CompletePasswordReset(ctx context.Context, tokenHash, newPasswordHash string) (uuid.UUID, error)
	CompleteEmailVerification(ctx context.Context, tokenHash string) (uuid.UUID, error)

	SetPendingTOTPSecret(ctx context.Context, userID uuid.UUID, encSecret []byte) error
	EnableTOTPWithBackupCodes(ctx context.Context, userID uuid.UUID, codeIDs []uuid.UUID, codeHashes []string) error
	ReplaceBackupCodes(ctx context.Context, userID uuid.UUID, codeIDs []uuid.UUID, codeHashes []string) error
	DisableTOTP(ctx context.Context, userID uuid.UUID) error
	ConsumeBackupCode(ctx context.Context, userID uuid.UUID, codeHash string) (bool, error)
	CountUnusedBackupCodes(ctx context.Context, userID uuid.UUID) (int64, error)

	GetUserIdentityByProviderUID(ctx context.Context, provider, providerUserID string) (*db.UserIdentity, error)
	ListUserIdentitiesByUserID(ctx context.Context, userID uuid.UUID) ([]db.UserIdentity, error)
	CreateUserIdentity(ctx context.Context, identityID, userID uuid.UUID, provider, providerUserID, providerEmail string) (*db.UserIdentity, error)
	CreateOAuthUserWithIdentity(ctx context.Context, userID, identityID uuid.UUID, email, fullName string, isEmailVerified bool, provider, providerUserID, providerEmail string) (*db.User, error)
	DeleteUserIdentityIfNotLast(ctx context.Context, userID uuid.UUID, provider string) error
}

type Service struct {
	repo          Repository
	tokenManager  *token.TokenManager
	mailer        mailer.Sender
	totpEncKey    [32]byte
	oauthRegistry *oauth.Registry
}

func NewService(repo Repository, tokenManager *token.TokenManager, mailerSender mailer.Sender, totpEncKey [32]byte, oauthRegistry *oauth.Registry) *Service {
	if oauthRegistry == nil {
		oauthRegistry = oauth.NewRegistry()
	}
	return &Service{
		repo:          repo,
		tokenManager:  tokenManager,
		mailer:        mailerSender,
		totpEncKey:    totpEncKey,
		oauthRegistry: oauthRegistry,
	}
}

func (s *Service) Register(ctx context.Context, email, password, fullName string, meta SessionMetadata) (*SessionResult, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	fullName = strings.TrimSpace(fullName)

	if fullName == "" {
		return nil, ErrFullNameRequired
	}
	if email == "" || !strings.Contains(email, "@") {
		return nil, ErrInvalidEmail
	}
	if len(password) < 8 {
		return nil, ErrPasswordTooShort
	}
	if len(password) > 128 {
		return nil, ErrPasswordTooLong
	}

	existing, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to verify existing user: %w", err)
	}
	if existing != nil {
		return nil, ErrUserAlreadyExists
	}

	hashedPassword, err := crypto.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	userID, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("failed to generate uuidv7: %w", err)
	}

	user, err := s.repo.CreateUser(ctx, userID, email, hashedPassword, fullName)
	if err != nil {
		if errors.Is(err, ErrUserAlreadyExists) {
			return nil, ErrUserAlreadyExists
		}
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Best-effort dispatch of email verification token
	_ = s.sendVerificationEmail(ctx, userID, user.Email, user.FullName)

	return s.issueNewSession(ctx, user, meta)
}

func (s *Service) Login(ctx context.Context, email, password string, meta SessionMetadata) (*LoginOutcome, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || len(password) == 0 || len(password) > 128 {
		return nil, ErrInvalidCredentials
	}

	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to load user: %w", err)
	}
	if user == nil || !user.PasswordHash.Valid {
		return nil, ErrInvalidCredentials
	}

	valid, err := crypto.ComparePassword(password, user.PasswordHash.String)
	if err != nil || !valid {
		return nil, ErrInvalidCredentials
	}

	if user.TotpEnabled {
		userID := database.PgtypeToUUID(user.ID)
		challengeToken, err := s.tokenManager.GenerateMFAChallengeToken(userID, user.Email)
		if err != nil {
			return nil, fmt.Errorf("failed to generate mfa challenge token: %w", err)
		}
		return &LoginOutcome{
			MFARequired:    true,
			ChallengeToken: challengeToken,
		}, nil
	}

	session, err := s.issueNewSession(ctx, user, meta)
	if err != nil {
		return nil, err
	}
	return &LoginOutcome{
		Session: session,
	}, nil
}

func (s *Service) VerifyTwoFactorLogin(ctx context.Context, challengeToken, code string, meta SessionMetadata) (*SessionResult, error) {
	if strings.TrimSpace(challengeToken) == "" {
		return nil, ErrInvalidMFAChallenge
	}

	claims, err := s.tokenManager.VerifyMFAChallengeToken(challengeToken)
	if err != nil {
		return nil, ErrInvalidMFAChallenge
	}

	user, err := s.repo.GetUserByID(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to load user: %w", err)
	}
	if user == nil || !user.TotpEnabled || len(user.TotpSecretEnc) == 0 {
		return nil, ErrInvalidMFAChallenge
	}

	secretBytes, err := crypto.DecryptAESGCM(s.totpEncKey, user.TotpSecretEnc)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt totp secret: %w", err)
	}

	ok, err := s.verifyTOTPOrBackupCode(ctx, claims.UserID, string(secretBytes), code)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrInvalidTOTPCode
	}

	return s.issueNewSession(ctx, user, meta)
}

func (s *Service) GetTwoFactorStatus(ctx context.Context, userID uuid.UUID) (*TOTPStatusDTO, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to load user: %w", err)
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}

	remaining, err := s.repo.CountUnusedBackupCodes(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to count backup codes: %w", err)
	}

	return &TOTPStatusDTO{
		Enabled:              user.TotpEnabled,
		BackupCodesRemaining: remaining,
	}, nil
}

func (s *Service) SetupTwoFactor(ctx context.Context, userID uuid.UUID) (*TOTPSetupDTO, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to load user: %w", err)
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}
	if user.TotpEnabled {
		return nil, ErrTOTPAlreadyEnabled
	}

	secret, err := crypto.GenerateTOTPSecret()
	if err != nil {
		return nil, err
	}

	encSecret, err := crypto.EncryptAESGCM(s.totpEncKey, []byte(secret))
	if err != nil {
		return nil, err
	}

	if err := s.repo.SetPendingTOTPSecret(ctx, userID, encSecret); err != nil {
		return nil, fmt.Errorf("failed to persist totp secret: %w", err)
	}

	return &TOTPSetupDTO{
		Secret:     secret,
		OTPAuthURL: crypto.BuildOTPAuthURI(totpIssuer, user.Email, secret),
	}, nil
}

func (s *Service) EnableTwoFactor(ctx context.Context, userID uuid.UUID, code string) (*BackupCodesDTO, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to load user: %w", err)
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}
	if user.TotpEnabled {
		return nil, ErrTOTPAlreadyEnabled
	}
	if len(user.TotpSecretEnc) == 0 {
		return nil, ErrTOTPNotSetup
	}

	secretBytes, err := crypto.DecryptAESGCM(s.totpEncKey, user.TotpSecretEnc)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt pending totp secret: %w", err)
	}

	if !crypto.VerifyTOTPCode(string(secretBytes), code, time.Now().UTC()) {
		return nil, ErrInvalidTOTPCode
	}

	plainCodes, hashes, codeIDs, err := generateBackupCodeBatch(backupCodeCount)
	if err != nil {
		return nil, err
	}

	if err := s.repo.EnableTOTPWithBackupCodes(ctx, userID, codeIDs, hashes); err != nil {
		return nil, fmt.Errorf("failed to activate totp: %w", err)
	}

	return &BackupCodesDTO{
		Enabled:     true,
		BackupCodes: plainCodes,
	}, nil
}

func (s *Service) DisableTwoFactor(ctx context.Context, userID uuid.UUID, password, code string) error {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to load user: %w", err)
	}
	if user == nil {
		return ErrInvalidCredentials
	}
	if !user.TotpEnabled || len(user.TotpSecretEnc) == 0 {
		return ErrTOTPNotEnabled
	}

	if user.PasswordHash.Valid {
		if len(password) == 0 || len(password) > 128 {
			return ErrInvalidCredentials
		}
		valid, err := crypto.ComparePassword(password, user.PasswordHash.String)
		if err != nil || !valid {
			return ErrInvalidCredentials
		}
	}

	secretBytes, err := crypto.DecryptAESGCM(s.totpEncKey, user.TotpSecretEnc)
	if err != nil {
		return fmt.Errorf("failed to decrypt totp secret: %w", err)
	}

	ok, err := s.verifyTOTPOrBackupCode(ctx, userID, string(secretBytes), code)
	if err != nil {
		return err
	}
	if !ok {
		return ErrInvalidTOTPCode
	}

	if err := s.repo.DisableTOTP(ctx, userID); err != nil {
		return fmt.Errorf("failed to disable totp: %w", err)
	}
	return nil
}

func (s *Service) RegenerateBackupCodes(ctx context.Context, userID uuid.UUID, code string) (*BackupCodesDTO, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to load user: %w", err)
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}
	if !user.TotpEnabled || len(user.TotpSecretEnc) == 0 {
		return nil, ErrTOTPNotEnabled
	}

	secretBytes, err := crypto.DecryptAESGCM(s.totpEncKey, user.TotpSecretEnc)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt totp secret: %w", err)
	}

	if !crypto.VerifyTOTPCode(string(secretBytes), code, time.Now().UTC()) {
		return nil, ErrInvalidTOTPCode
	}

	plainCodes, hashes, codeIDs, err := generateBackupCodeBatch(backupCodeCount)
	if err != nil {
		return nil, err
	}

	if err := s.repo.ReplaceBackupCodes(ctx, userID, codeIDs, hashes); err != nil {
		return nil, fmt.Errorf("failed to regenerate backup codes: %w", err)
	}

	return &BackupCodesDTO{
		Enabled:     true,
		BackupCodes: plainCodes,
	}, nil
}

func (s *Service) verifyTOTPOrBackupCode(ctx context.Context, userID uuid.UUID, secret, code string) (bool, error) {
	if crypto.VerifyTOTPCode(secret, code, time.Now().UTC()) {
		return true, nil
	}

	normalized := crypto.NormalizeBackupCode(code)
	if len(normalized) == 8 {
		consumed, err := s.repo.ConsumeBackupCode(ctx, userID, crypto.HashBackupCode(code))
		if err != nil {
			return false, fmt.Errorf("failed to verify backup code: %w", err)
		}
		if consumed {
			return true, nil
		}
	}

	return false, nil
}

func generateBackupCodeBatch(count int) ([]string, []string, []uuid.UUID, error) {
	plain, hashes, err := crypto.GenerateBackupCodes(count)
	if err != nil {
		return nil, nil, nil, err
	}
	ids := make([]uuid.UUID, count)
	for i := 0; i < count; i++ {
		id, err := uuid.NewV7()
		if err != nil {
			return nil, nil, nil, fmt.Errorf("failed to generate backup code id: %w", err)
		}
		ids[i] = id
	}
	return plain, hashes, ids, nil
}

func (s *Service) RefreshSession(ctx context.Context, rawRefreshToken string) (*SessionResult, error) {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return nil, ErrTokenInvalid
	}

	hash := token.HashToken(rawRefreshToken)
	row, err := s.repo.GetRefreshTokenWithFamilyByHash(ctx, hash)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch refresh token: %w", err)
	}
	if row == nil {
		return nil, ErrTokenInvalid
	}

	familyID := database.PgtypeToUUID(row.FamilyID)
	userID := database.PgtypeToUUID(row.UserID)
	consumedID := database.PgtypeToUUID(row.ID)

	if row.FamilyIsRevoked {
		return nil, ErrTokenInvalid
	}

	// RFC 6819 Reuse Detection: presenting an already-consumed refresh token revokes the entire family.
	if row.IsConsumed {
		_ = s.repo.RevokeTokenFamily(ctx, familyID)
		return nil, ErrTokenReuseDetected
	}

	if !row.ExpiresAt.Valid || row.ExpiresAt.Time.Before(time.Now().UTC()) {
		return nil, ErrTokenInvalid
	}

	newRawToken, newTokenHash, err := token.GenerateOpaqueToken()
	if err != nil {
		return nil, err
	}
	newTokenID, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("failed to generate token id: %w", err)
	}
	newExpiresAt := time.Now().UTC().Add(refreshTokenDuration)

	if err := s.repo.RotateRefreshToken(ctx, consumedID, newTokenID, familyID, userID, newTokenHash, newExpiresAt); err != nil {
		if errors.Is(err, ErrTokenReuseDetected) {
			_ = s.repo.RevokeTokenFamily(ctx, familyID)
			return nil, ErrTokenReuseDetected
		}
		return nil, fmt.Errorf("failed to rotate refresh token: %w", err)
	}

	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to load user: %w", err)
	}
	if user == nil {
		return nil, ErrTokenInvalid
	}

	accessToken, err := s.tokenManager.GenerateAccessToken(userID, user.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	return &SessionResult{
		Auth: AuthResult{
			AccessToken: accessToken,
			User:        mapUserDTO(user),
		},
		RawRefreshToken:  newRawToken,
		RefreshExpiresAt: newExpiresAt,
	}, nil
}

func (s *Service) Logout(ctx context.Context, rawRefreshToken string) error {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return nil
	}

	row, err := s.repo.GetRefreshTokenWithFamilyByHash(ctx, token.HashToken(rawRefreshToken))
	if err != nil || row == nil {
		return err
	}

	return s.repo.RevokeTokenFamily(ctx, database.PgtypeToUUID(row.FamilyID))
}

func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || !strings.Contains(email, "@") {
		return ErrInvalidEmail
	}

	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("failed to look up user: %w", err)
	}
	// Never reveal whether email exists
	if user == nil {
		return nil
	}

	rawToken, tokenHash, err := token.GenerateOpaqueToken()
	if err != nil {
		return err
	}
	tokenID, err := uuid.NewV7()
	if err != nil {
		return err
	}

	expiresAt := time.Now().UTC().Add(passwordResetDuration)
	if err := s.repo.IssueVerificationToken(
		ctx,
		tokenID,
		database.PgtypeToUUID(user.ID),
		tokenHash,
		TokenTypePasswordReset,
		expiresAt,
	); err != nil {
		return fmt.Errorf("failed to issue reset token: %w", err)
	}

	if s.mailer != nil {
		return s.mailer.SendPasswordReset(ctx, user.Email, user.FullName, rawToken)
	}
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, rawToken, newPassword string) error {
	if strings.TrimSpace(rawToken) == "" {
		return ErrVerificationTokenInvalid
	}
	if len(newPassword) < 8 {
		return ErrPasswordTooShort
	}
	if len(newPassword) > 128 {
		return ErrPasswordTooLong
	}

	hashedPassword, err := crypto.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	_, err = s.repo.CompletePasswordReset(ctx, token.HashToken(rawToken), hashedPassword)
	return err
}

func (s *Service) VerifyEmail(ctx context.Context, rawToken string) error {
	if strings.TrimSpace(rawToken) == "" {
		return ErrVerificationTokenInvalid
	}

	_, err := s.repo.CompleteEmailVerification(ctx, token.HashToken(rawToken))
	return err
}

func (s *Service) ResendVerification(ctx context.Context, userID uuid.UUID) error {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to load user: %w", err)
	}
	if user == nil {
		return ErrInvalidCredentials
	}
	if user.IsEmailVerified {
		return ErrAlreadyVerified
	}

	return s.sendVerificationEmail(ctx, userID, user.Email, user.FullName)
}

func (s *Service) sendVerificationEmail(ctx context.Context, userID uuid.UUID, email, fullName string) error {
	rawToken, tokenHash, err := token.GenerateOpaqueToken()
	if err != nil {
		return err
	}
	tokenID, err := uuid.NewV7()
	if err != nil {
		return err
	}

	expiresAt := time.Now().UTC().Add(emailVerificationDuration)
	if err := s.repo.IssueVerificationToken(ctx, tokenID, userID, tokenHash, TokenTypeEmailVerification, expiresAt); err != nil {
		return err
	}

	if s.mailer != nil {
		return s.mailer.SendEmailVerification(ctx, email, fullName, rawToken)
	}
	return nil
}

func (s *Service) issueNewSession(ctx context.Context, user *db.User, meta SessionMetadata) (*SessionResult, error) {
	userID := database.PgtypeToUUID(user.ID)

	accessToken, err := s.tokenManager.GenerateAccessToken(userID, user.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	rawRefresh, refreshHash, err := token.GenerateOpaqueToken()
	if err != nil {
		return nil, err
	}
	familyID, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("failed to generate family id: %w", err)
	}
	tokenID, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("failed to generate token id: %w", err)
	}
	expiresAt := time.Now().UTC().Add(refreshTokenDuration)

	if err := s.repo.CreateRefreshSession(ctx, familyID, tokenID, userID, refreshHash, meta, expiresAt); err != nil {
		return nil, fmt.Errorf("failed to create refresh session: %w", err)
	}

	return &SessionResult{
		Auth: AuthResult{
			AccessToken: accessToken,
			User:        mapUserDTO(user),
		},
		RawRefreshToken:  rawRefresh,
		RefreshExpiresAt: expiresAt,
	}, nil
}

func mapUserDTO(user *db.User) UserDTO {
	return UserDTO{
		ID:              database.PgtypeToUUID(user.ID),
		Email:           user.Email,
		FullName:        user.FullName,
		IsEmailVerified: user.IsEmailVerified,
		TotpEnabled:     user.TotpEnabled,
	}
}

type oauthStateCookiePayload struct {
	Nonce        string `json:"nonce"`
	CodeVerifier string `json:"codeVerifier"`
}

func (s *Service) ListOAuthProviders() []oauth.ProviderDescriptor {
	return s.oauthRegistry.List()
}

func (s *Service) StartOAuth(
	providerName, intent string,
	linkUserID uuid.UUID,
	redirectParam string,
) (*OAuthStartResult, error) {
	provider, err := s.oauthRegistry.Get(providerName)
	if err != nil {
		return nil, ErrOAuthProviderNotFound
	}

	if intent == "" {
		intent = "login"
	}
	if intent != "login" && intent != "link" {
		return nil, ErrInvalidOAuthState
	}

	var linkedUIDPtr *uuid.UUID
	if intent == "link" {
		if linkUserID == uuid.Nil {
			return nil, ErrInvalidCredentials
		}
		linkedUIDPtr = &linkUserID
	}

	nonce, _, err := token.GenerateOpaqueToken()
	if err != nil {
		return nil, err
	}
	codeVerifier, codeChallenge, err := oauth.GeneratePKCE()
	if err != nil {
		return nil, err
	}

	safeRedirect := sanitizeRelativeRedirect(redirectParam)
	stateJWT, err := s.tokenManager.GenerateOAuthStateToken(provider.Name(), intent, linkedUIDPtr, safeRedirect, nonce)
	if err != nil {
		return nil, err
	}

	cookieJSON, err := json.Marshal(oauthStateCookiePayload{
		Nonce:        nonce,
		CodeVerifier: codeVerifier,
	})
	if err != nil {
		return nil, err
	}
	encCookie, err := crypto.EncryptAESGCM(s.totpEncKey, cookieJSON)
	if err != nil {
		return nil, err
	}

	return &OAuthStartResult{
		AuthURL:         provider.AuthCodeURL(stateJWT, codeChallenge),
		Provider:        provider.Name(),
		Mode:            string(provider.Mode()),
		EncryptedCookie: url.QueryEscape(string(encCookieHexEncode(encCookie))),
	}, nil
}

func (s *Service) CompleteOAuthCallback(
	ctx context.Context,
	providerName, code, stateJWT, encryptedCookie string,
	callerUserID uuid.UUID,
	meta SessionMetadata,
) (*OAuthCallbackOutcome, error) {
	provider, err := s.oauthRegistry.Get(providerName)
	if err != nil {
		return nil, ErrOAuthProviderNotFound
	}

	if strings.TrimSpace(code) == "" || strings.TrimSpace(stateJWT) == "" || strings.TrimSpace(encryptedCookie) == "" {
		return nil, ErrInvalidOAuthState
	}

	claims, err := s.tokenManager.VerifyOAuthStateToken(stateJWT)
	if err != nil || !strings.EqualFold(claims.Provider, provider.Name()) {
		return nil, ErrInvalidOAuthState
	}

	rawCookie, err := url.QueryUnescape(encryptedCookie)
	if err != nil {
		return nil, ErrInvalidOAuthState
	}
	cipherBytes, err := decodeCookieHex(rawCookie)
	if err != nil {
		return nil, ErrInvalidOAuthState
	}
	plainJSON, err := crypto.DecryptAESGCM(s.totpEncKey, cipherBytes)
	if err != nil {
		return nil, ErrInvalidOAuthState
	}

	var cookiePayload oauthStateCookiePayload
	if err := json.Unmarshal(plainJSON, &cookiePayload); err != nil {
		return nil, ErrInvalidOAuthState
	}
	if subtle.ConstantTimeCompare([]byte(cookiePayload.Nonce), []byte(claims.Nonce)) != 1 {
		return nil, ErrInvalidOAuthState
	}

	profile, err := provider.ExchangeAndFetchProfile(ctx, code, cookiePayload.CodeVerifier)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrOAuthExchangeFailed, err)
	}
	profile.Email = strings.TrimSpace(strings.ToLower(profile.Email))

	if claims.Intent == "link" {
		if claims.LinkUserID == nil || callerUserID == uuid.Nil || *claims.LinkUserID != callerUserID {
			return nil, ErrInvalidOAuthState
		}
		existingIdentity, err := s.repo.GetUserIdentityByProviderUID(ctx, provider.Name(), profile.ProviderUserID)
		if err != nil {
			return nil, fmt.Errorf("failed to inspect identity: %w", err)
		}
		if existingIdentity != nil {
			if database.PgtypeToUUID(existingIdentity.UserID) != callerUserID {
				return nil, ErrIdentityAlreadyLinked
			}
			return &OAuthCallbackOutcome{
				Intent:         "link",
				LinkedProvider: provider.Name(),
				SafeRedirect:   claims.SafeRedirect,
			}, nil
		}

		identityID, err := uuid.NewV7()
		if err != nil {
			return nil, err
		}
		if _, err := s.repo.CreateUserIdentity(ctx, identityID, callerUserID, provider.Name(), profile.ProviderUserID, profile.Email); err != nil {
			return nil, err
		}
		return &OAuthCallbackOutcome{
			Intent:         "link",
			LinkedProvider: provider.Name(),
			SafeRedirect:   claims.SafeRedirect,
		}, nil
	}

	// Intent == "login"
	existingIdentity, err := s.repo.GetUserIdentityByProviderUID(ctx, provider.Name(), profile.ProviderUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to lookup oauth identity: %w", err)
	}

	var resolvedUser *db.User
	if existingIdentity != nil {
		resolvedUser, err = s.repo.GetUserByID(ctx, database.PgtypeToUUID(existingIdentity.UserID))
		if err != nil {
			return nil, fmt.Errorf("failed to load linked user: %w", err)
		}
		if resolvedUser == nil {
			return nil, ErrInvalidCredentials
		}
	} else {
		existingByEmail, err := s.repo.GetUserByEmail(ctx, profile.Email)
		if err != nil {
			return nil, fmt.Errorf("failed to check email account: %w", err)
		}
		if existingByEmail != nil {
			// Strict Pre-ATO Guard: auto-link ONLY when both Google asserts email_verified AND existing user is verified.
			if provider.Name() != "google" || !profile.EmailVerified || !existingByEmail.IsEmailVerified {
				return nil, ErrOAuthAccountLinkRequired
			}
			identityID, err := uuid.NewV7()
			if err != nil {
				return nil, err
			}
			if _, err := s.repo.CreateUserIdentity(
				ctx,
				identityID,
				database.PgtypeToUUID(existingByEmail.ID),
				provider.Name(),
				profile.ProviderUserID,
				profile.Email,
			); err != nil {
				return nil, err
			}
			resolvedUser = existingByEmail
		} else {
			userID, err := uuid.NewV7()
			if err != nil {
				return nil, err
			}
			identityID, err := uuid.NewV7()
			if err != nil {
				return nil, err
			}
			verifiedOnCreate := provider.Name() == "google" && profile.EmailVerified
			resolvedUser, err = s.repo.CreateOAuthUserWithIdentity(
				ctx,
				userID,
				identityID,
				profile.Email,
				profile.FullName,
				verifiedOnCreate,
				provider.Name(),
				profile.ProviderUserID,
				profile.Email,
			)
			if err != nil {
				return nil, err
			}
		}
	}

	if resolvedUser.TotpEnabled {
		uid := database.PgtypeToUUID(resolvedUser.ID)
		challengeTok, err := s.tokenManager.GenerateMFAChallengeToken(uid, resolvedUser.Email)
		if err != nil {
			return nil, fmt.Errorf("failed to generate mfa challenge token: %w", err)
		}
		return &OAuthCallbackOutcome{
			Intent:         "login",
			MFARequired:    true,
			ChallengeToken: challengeTok,
			SafeRedirect:   claims.SafeRedirect,
		}, nil
	}

	session, err := s.issueNewSession(ctx, resolvedUser, meta)
	if err != nil {
		return nil, err
	}
	return &OAuthCallbackOutcome{
		Intent:       "login",
		SafeRedirect: claims.SafeRedirect,
		Session:      session,
	}, nil
}

func (s *Service) ListUserIdentities(ctx context.Context, userID uuid.UUID) (*UserIdentitiesDTO, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to load user: %w", err)
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}

	rows, err := s.repo.ListUserIdentitiesByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list user identities: %w", err)
	}

	items := make([]UserIdentityDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, UserIdentityDTO{
			ID:            database.PgtypeToUUID(r.ID),
			Provider:      r.Provider,
			ProviderEmail: r.ProviderEmail,
			CreatedAt:     r.CreatedAt.Time.UTC().Format(time.RFC3339),
		})
	}

	return &UserIdentitiesDTO{
		HasPassword: user.PasswordHash.Valid,
		Identities:  items,
	}, nil
}

func (s *Service) UnlinkUserIdentity(ctx context.Context, userID uuid.UUID, providerName string) error {
	cleanProvider := strings.ToLower(strings.TrimSpace(providerName))
	if cleanProvider != "google" && cleanProvider != "facebook" {
		return ErrIdentityNotFound
	}
	return s.repo.DeleteUserIdentityIfNotLast(ctx, userID, cleanProvider)
}

func sanitizeRelativeRedirect(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || !strings.HasPrefix(trimmed, "/") || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/\\") {
		return ""
	}
	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] < 0x20 || trimmed[i] == '\\' {
			return ""
		}
	}
	return trimmed
}

func encCookieHexEncode(data []byte) []byte {
	const hexDigits = "0123456789abcdef"
	out := make([]byte, len(data)*2)
	for i, b := range data {
		out[i*2] = hexDigits[b>>4]
		out[i*2+1] = hexDigits[b&0x0f]
	}
	return out
}

func decodeCookieHex(s string) ([]byte, error) {
	if len(s)%2 != 0 {
		return nil, errors.New("odd hex length")
	}
	out := make([]byte, len(s)/2)
	for i := 0; i < len(out); i++ {
		hi, ok1 := hexVal(s[i*2])
		lo, ok2 := hexVal(s[i*2+1])
		if !ok1 || !ok2 {
			return nil, errors.New("invalid hex char")
		}
		out[i] = (hi << 4) | lo
	}
	return out, nil
}

func hexVal(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	default:
		return 0, false
	}
}
