package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/crypto"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/token"
)

type mockMailer struct {
	lastVerificationToken string
	lastResetToken        string
}

func (m *mockMailer) SendEmailVerification(ctx context.Context, toEmail, fullName, tok string) error {
	m.lastVerificationToken = tok
	return nil
}

func (m *mockMailer) SendPasswordReset(ctx context.Context, toEmail, fullName, tok string) error {
	m.lastResetToken = tok
	return nil
}

func (m *mockMailer) SendWorkspaceInvitation(ctx context.Context, toEmail, workspaceName, role, tok string) error {
	return nil
}

type mockVerificationRecord struct {
	id        uuid.UUID
	userID    uuid.UUID
	tokenHash string
	tokenType string
	expiresAt time.Time
	consumed  bool
}

type mockBackupCodeRecord struct {
	id       uuid.UUID
	userID   uuid.UUID
	codeHash string
	used     bool
}

type MockAuthRepo struct {
	users              map[string]*db.User
	families           map[uuid.UUID]*db.RefreshTokenFamily
	refreshTokens      map[string]*db.RefreshToken // key: tokenHash
	verificationTokens []*mockVerificationRecord
	backupCodes        []*mockBackupCodeRecord
}

func NewMockAuthRepo() *MockAuthRepo {
	return &MockAuthRepo{
		users:         make(map[string]*db.User),
		families:      make(map[uuid.UUID]*db.RefreshTokenFamily),
		refreshTokens: make(map[string]*db.RefreshToken),
	}
}

var testTOTPEncKey = [32]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32}

func (m *MockAuthRepo) CreateUser(ctx context.Context, id uuid.UUID, email, passwordHash, fullName string) (*db.User, error) {
	if _, exists := m.users[email]; exists {
		return nil, ErrUserAlreadyExists
	}
	u := &db.User{
		ID:              database.UUIDToPgtype(id),
		Email:           email,
		PasswordHash:    database.TextToPgtype(passwordHash),
		FullName:        fullName,
		IsEmailVerified: false,
		TotpEnabled:     false,
	}
	m.users[email] = u
	return u, nil
}

func (m *MockAuthRepo) GetUserByEmail(ctx context.Context, email string) (*db.User, error) {
	u, ok := m.users[email]
	if !ok {
		return nil, nil
	}
	return u, nil
}

func (m *MockAuthRepo) GetUserByID(ctx context.Context, id uuid.UUID) (*db.User, error) {
	for _, u := range m.users {
		if database.PgtypeToUUID(u.ID) == id {
			return u, nil
		}
	}
	return nil, nil
}

func (m *MockAuthRepo) CreateRefreshSession(
	ctx context.Context,
	familyID, tokenID, userID uuid.UUID,
	tokenHash string,
	meta SessionMetadata,
	expiresAt time.Time,
) error {
	m.families[familyID] = &db.RefreshTokenFamily{
		ID:        database.UUIDToPgtype(familyID),
		UserID:    database.UUIDToPgtype(userID),
		IsRevoked: false,
	}
	m.refreshTokens[tokenHash] = &db.RefreshToken{
		ID:         database.UUIDToPgtype(tokenID),
		FamilyID:   database.UUIDToPgtype(familyID),
		UserID:     database.UUIDToPgtype(userID),
		TokenHash:  tokenHash,
		IsConsumed: false,
		ExpiresAt:  database.TimestamptzToPgtype(expiresAt),
	}
	return nil
}

func (m *MockAuthRepo) GetRefreshTokenWithFamilyByHash(ctx context.Context, tokenHash string) (*db.GetRefreshTokenWithFamilyByHashRow, error) {
	rt, ok := m.refreshTokens[tokenHash]
	if !ok {
		return nil, nil
	}
	fam := m.families[database.PgtypeToUUID(rt.FamilyID)]
	return &db.GetRefreshTokenWithFamilyByHashRow{
		ID:              rt.ID,
		FamilyID:        rt.FamilyID,
		UserID:          rt.UserID,
		TokenHash:       rt.TokenHash,
		ParentTokenID:   rt.ParentTokenID,
		IsConsumed:      rt.IsConsumed,
		ConsumedAt:      rt.ConsumedAt,
		ExpiresAt:       rt.ExpiresAt,
		CreatedAt:       rt.CreatedAt,
		FamilyIsRevoked: fam != nil && fam.IsRevoked,
	}, nil
}

func (m *MockAuthRepo) RotateRefreshToken(
	ctx context.Context,
	consumedTokenID, newTokenID, familyID, userID uuid.UUID,
	newTokenHash string,
	expiresAt time.Time,
) error {
	for _, rt := range m.refreshTokens {
		if database.PgtypeToUUID(rt.ID) == consumedTokenID {
			if rt.IsConsumed {
				return ErrTokenReuseDetected
			}
			rt.IsConsumed = true
			rt.ConsumedAt = pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
		}
	}
	m.refreshTokens[newTokenHash] = &db.RefreshToken{
		ID:            database.UUIDToPgtype(newTokenID),
		FamilyID:      database.UUIDToPgtype(familyID),
		UserID:        database.UUIDToPgtype(userID),
		TokenHash:     newTokenHash,
		ParentTokenID: database.UUIDToPgtype(consumedTokenID),
		IsConsumed:    false,
		ExpiresAt:     database.TimestamptzToPgtype(expiresAt),
	}
	return nil
}

func (m *MockAuthRepo) RevokeTokenFamily(ctx context.Context, familyID uuid.UUID) error {
	if fam, ok := m.families[familyID]; ok {
		fam.IsRevoked = true
	}
	return nil
}

func (m *MockAuthRepo) IssueVerificationToken(ctx context.Context, tokenID, userID uuid.UUID, tokenHash, tokenType string, expiresAt time.Time) error {
	for _, rec := range m.verificationTokens {
		if rec.userID == userID && rec.tokenType == tokenType && !rec.consumed {
			rec.consumed = true
		}
	}
	m.verificationTokens = append(m.verificationTokens, &mockVerificationRecord{
		id:        tokenID,
		userID:    userID,
		tokenHash: tokenHash,
		tokenType: tokenType,
		expiresAt: expiresAt,
	})
	return nil
}

func (m *MockAuthRepo) CompletePasswordReset(ctx context.Context, tokenHash, newPasswordHash string) (uuid.UUID, error) {
	for _, rec := range m.verificationTokens {
		if rec.tokenHash == tokenHash && rec.tokenType == TokenTypePasswordReset && !rec.consumed && rec.expiresAt.After(time.Now().UTC()) {
			rec.consumed = true
			for _, u := range m.users {
				if database.PgtypeToUUID(u.ID) == rec.userID {
					u.PasswordHash = database.TextToPgtype(newPasswordHash)
				}
			}
			for _, fam := range m.families {
				if database.PgtypeToUUID(fam.UserID) == rec.userID {
					fam.IsRevoked = true
				}
			}
			return rec.userID, nil
		}
	}
	return uuid.Nil, ErrVerificationTokenInvalid
}

func (m *MockAuthRepo) CompleteEmailVerification(ctx context.Context, tokenHash string) (uuid.UUID, error) {
	for _, rec := range m.verificationTokens {
		if rec.tokenHash == tokenHash && rec.tokenType == TokenTypeEmailVerification && !rec.consumed && rec.expiresAt.After(time.Now().UTC()) {
			rec.consumed = true
			for _, u := range m.users {
				if database.PgtypeToUUID(u.ID) == rec.userID {
					u.IsEmailVerified = true
				}
			}
			return rec.userID, nil
		}
	}
	return uuid.Nil, ErrVerificationTokenInvalid
}

func (m *MockAuthRepo) SetPendingTOTPSecret(ctx context.Context, userID uuid.UUID, encSecret []byte) error {
	for _, u := range m.users {
		if database.PgtypeToUUID(u.ID) == userID {
			u.TotpSecretEnc = encSecret
			u.TotpEnabled = false
		}
	}
	return nil
}

func (m *MockAuthRepo) EnableTOTPWithBackupCodes(ctx context.Context, userID uuid.UUID, codeIDs []uuid.UUID, codeHashes []string) error {
	for _, u := range m.users {
		if database.PgtypeToUUID(u.ID) == userID {
			u.TotpEnabled = true
		}
	}
	return m.ReplaceBackupCodes(ctx, userID, codeIDs, codeHashes)
}

func (m *MockAuthRepo) ReplaceBackupCodes(ctx context.Context, userID uuid.UUID, codeIDs []uuid.UUID, codeHashes []string) error {
	filtered := make([]*mockBackupCodeRecord, 0, len(m.backupCodes))
	for _, bc := range m.backupCodes {
		if bc.userID != userID {
			filtered = append(filtered, bc)
		}
	}
	for i := range codeHashes {
		filtered = append(filtered, &mockBackupCodeRecord{
			id:       codeIDs[i],
			userID:   userID,
			codeHash: codeHashes[i],
		})
	}
	m.backupCodes = filtered
	return nil
}

func (m *MockAuthRepo) DisableTOTP(ctx context.Context, userID uuid.UUID) error {
	for _, u := range m.users {
		if database.PgtypeToUUID(u.ID) == userID {
			u.TotpEnabled = false
			u.TotpSecretEnc = nil
		}
	}
	return m.ReplaceBackupCodes(ctx, userID, nil, nil)
}

func (m *MockAuthRepo) ConsumeBackupCode(ctx context.Context, userID uuid.UUID, codeHash string) (bool, error) {
	for _, bc := range m.backupCodes {
		if bc.userID == userID && bc.codeHash == codeHash && !bc.used {
			bc.used = true
			return true, nil
		}
	}
	return false, nil
}

func (m *MockAuthRepo) CountUnusedBackupCodes(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	for _, bc := range m.backupCodes {
		if bc.userID == userID && !bc.used {
			count++
		}
	}
	return count, nil
}

func TestAuthService_Register_Success(t *testing.T) {
	repo := NewMockAuthRepo()
	tm := token.NewTokenManager("test-secret-key-min-32-bytes-long!", 15*time.Minute)
	mail := &mockMailer{}
	svc := NewService(repo, tm, mail, testTOTPEncKey)

	ctx := context.Background()
	res, err := svc.Register(ctx, "test@example.com", "securePassword123", "Test User", SessionMetadata{})
	if err != nil {
		t.Fatalf("expected successful registration, got: %v", err)
	}

	if res.Auth.AccessToken == "" || res.RawRefreshToken == "" {
		t.Errorf("expected access and refresh tokens to be generated")
	}
	if res.Auth.User.Email != "test@example.com" {
		t.Errorf("expected email test@example.com, got %s", res.Auth.User.Email)
	}
	if mail.lastVerificationToken == "" {
		t.Errorf("expected verification email token to be dispatched on register")
	}
}

func TestAuthService_Register_DuplicateEmail(t *testing.T) {
	repo := NewMockAuthRepo()
	tm := token.NewTokenManager("test-secret-key-min-32-bytes-long!", 15*time.Minute)
	svc := NewService(repo, tm, &mockMailer{}, testTOTPEncKey)

	ctx := context.Background()
	_, _ = svc.Register(ctx, "test@example.com", "securePassword123", "Test User", SessionMetadata{})

	_, err := svc.Register(ctx, "test@example.com", "anotherPassword123", "Duplicate User", SessionMetadata{})
	if !errors.Is(err, ErrUserAlreadyExists) {
		t.Fatalf("expected ErrUserAlreadyExists, got %v", err)
	}
}

func TestAuthService_Register_InvalidInputs(t *testing.T) {
	repo := NewMockAuthRepo()
	tm := token.NewTokenManager("test-secret-key-min-32-bytes-long!", 15*time.Minute)
	svc := NewService(repo, tm, &mockMailer{}, testTOTPEncKey)

	ctx := context.Background()

	if _, err := svc.Register(ctx, "test@example.com", "securePassword123", "   ", SessionMetadata{}); !errors.Is(err, ErrFullNameRequired) {
		t.Errorf("expected ErrFullNameRequired, got %v", err)
	}
	if _, err := svc.Register(ctx, "test@example.com", "short", "Test User", SessionMetadata{}); !errors.Is(err, ErrPasswordTooShort) {
		t.Errorf("expected ErrPasswordTooShort, got %v", err)
	}
	if _, err := svc.Register(ctx, "invalid-email", "securePassword123", "Test User", SessionMetadata{}); !errors.Is(err, ErrInvalidEmail) {
		t.Errorf("expected ErrInvalidEmail, got %v", err)
	}
}

func TestAuthService_Login_SuccessAndInvalid(t *testing.T) {
	repo := NewMockAuthRepo()
	tm := token.NewTokenManager("test-secret-key-min-32-bytes-long!", 15*time.Minute)
	svc := NewService(repo, tm, &mockMailer{}, testTOTPEncKey)

	ctx := context.Background()
	password := "correctPassword123"
	hash, _ := crypto.HashPassword(password)
	id, _ := uuid.NewV7()
	_, _ = repo.CreateUser(ctx, id, "login@example.com", hash, "Login User")

	res, err := svc.Login(ctx, "login@example.com", password, SessionMetadata{})
	if err != nil {
		t.Fatalf("expected successful login, got %v", err)
	}
	if res.MFARequired || res.Session == nil || res.Session.Auth.AccessToken == "" || res.Session.RawRefreshToken == "" {
		t.Errorf("expected direct session with access and refresh tokens")
	}

	if _, err := svc.Login(ctx, "login@example.com", "wrongPassword", SessionMetadata{}); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthService_RefreshRotation_And_ReuseDetection(t *testing.T) {
	repo := NewMockAuthRepo()
	tm := token.NewTokenManager("test-secret-key-min-32-bytes-long!", 15*time.Minute)
	svc := NewService(repo, tm, &mockMailer{}, testTOTPEncKey)

	ctx := context.Background()
	s1, err := svc.Register(ctx, "rotate@example.com", "password123", "Rotate User", SessionMetadata{})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	// Legitimate rotation T1 -> T2
	s2, err := svc.RefreshSession(ctx, s1.RawRefreshToken)
	if err != nil {
		t.Fatalf("expected first refresh to succeed, got %v", err)
	}
	if s2.RawRefreshToken == s1.RawRefreshToken {
		t.Fatalf("expected rotated refresh token to differ from original")
	}

	// Replay attack: re-submitting T1 must trigger reuse detection and revoke family
	_, err = svc.RefreshSession(ctx, s1.RawRefreshToken)
	if !errors.Is(err, ErrTokenReuseDetected) {
		t.Fatalf("expected ErrTokenReuseDetected on replay, got %v", err)
	}

	// Subsequent attempt with legitimate T2 must also fail because entire family was revoked
	_, err = svc.RefreshSession(ctx, s2.RawRefreshToken)
	if !errors.Is(err, ErrTokenInvalid) {
		t.Fatalf("expected ErrTokenInvalid after family revocation, got %v", err)
	}
}

func TestAuthService_EmailVerification_And_PasswordReset(t *testing.T) {
	repo := NewMockAuthRepo()
	tm := token.NewTokenManager("test-secret-key-min-32-bytes-long!", 15*time.Minute)
	mail := &mockMailer{}
	svc := NewService(repo, tm, mail, testTOTPEncKey)

	ctx := context.Background()
	s1, err := svc.Register(ctx, "verify@example.com", "oldPassword123", "Verify User", SessionMetadata{})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	// 1. Verify email using token sent on register
	if err := svc.VerifyEmail(ctx, mail.lastVerificationToken); err != nil {
		t.Fatalf("expected email verification to succeed: %v", err)
	}
	u, _ := repo.GetUserByEmail(ctx, "verify@example.com")
	if !u.IsEmailVerified {
		t.Errorf("expected user to be marked email verified")
	}

	// Reusing verification token must fail
	if err := svc.VerifyEmail(ctx, mail.lastVerificationToken); !errors.Is(err, ErrVerificationTokenInvalid) {
		t.Errorf("expected ErrVerificationTokenInvalid on replay, got %v", err)
	}

	// 2. Forgot password -> Reset password -> Old refresh session revoked
	if err := svc.ForgotPassword(ctx, "verify@example.com"); err != nil {
		t.Fatalf("forgot password failed: %v", err)
	}
	if mail.lastResetToken == "" {
		t.Fatalf("expected reset token to be emailed")
	}

	if err := svc.ResetPassword(ctx, mail.lastResetToken, "newPassword456"); err != nil {
		t.Fatalf("reset password failed: %v", err)
	}

	// Old refresh token should be revoked
	if _, err := svc.RefreshSession(ctx, s1.RawRefreshToken); !errors.Is(err, ErrTokenInvalid) {
		t.Errorf("expected old refresh session to be revoked after password reset, got %v", err)
	}

	// Old password should fail; new password should succeed
	if _, err := svc.Login(ctx, "verify@example.com", "oldPassword123", SessionMetadata{}); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("expected old password to be rejected")
	}
	if _, err := svc.Login(ctx, "verify@example.com", "newPassword456", SessionMetadata{}); err != nil {
		t.Errorf("expected new password to succeed: %v", err)
	}
}

func TestAuthService_TwoFactorTOTP_LifecycleAndLoginChallenge(t *testing.T) {
	repo := NewMockAuthRepo()
	tm := token.NewTokenManager("test-secret-key-min-32-bytes-long!", 15*time.Minute)
	svc := NewService(repo, tm, &mockMailer{}, testTOTPEncKey)
	ctx := context.Background()

	reg, err := svc.Register(ctx, "mfa@example.com", "superSecret123", "MFA User", SessionMetadata{})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	userID := reg.Auth.User.ID

	// 1. Setup generates Base32 secret + otpauth URL without enabling 2FA yet
	setup, err := svc.SetupTwoFactor(ctx, userID)
	if err != nil {
		t.Fatalf("setup 2fa failed: %v", err)
	}
	if setup.Secret == "" || setup.OTPAuthURL == "" {
		t.Fatalf("expected non-empty TOTP secret and otpauthUrl")
	}

	// 2. Enable rejects invalid TOTP code, succeeds on valid RFC 6238 code
	if _, err := svc.EnableTwoFactor(ctx, userID, "000000"); !errors.Is(err, ErrInvalidTOTPCode) {
		t.Fatalf("expected ErrInvalidTOTPCode on bad code, got %v", err)
	}
	validCode, err := crypto.GenerateTOTPCode(setup.Secret, time.Now().UTC())
	if err != nil {
		t.Fatalf("GenerateTOTPCode failed: %v", err)
	}
	enabledRes, err := svc.EnableTwoFactor(ctx, userID, validCode)
	if err != nil {
		t.Fatalf("enable 2fa failed: %v", err)
	}
	if !enabledRes.Enabled || len(enabledRes.BackupCodes) != 10 {
		t.Fatalf("expected enabled=true and 10 backup codes, got enabled=%v count=%d", enabledRes.Enabled, len(enabledRes.BackupCodes))
	}

	// Setup again must be rejected while enabled
	if _, err := svc.SetupTwoFactor(ctx, userID); !errors.Is(err, ErrTOTPAlreadyEnabled) {
		t.Fatalf("expected ErrTOTPAlreadyEnabled, got %v", err)
	}

	// 3. Login returns MFA challenge instead of session
	loginOut, err := svc.Login(ctx, "mfa@example.com", "superSecret123", SessionMetadata{})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if !loginOut.MFARequired || loginOut.ChallengeToken == "" || loginOut.Session != nil {
		t.Fatalf("expected mfaRequired=true with challengeToken and nil session")
	}

	// Challenge token must NOT authenticate regular API endpoints
	if _, err := tm.VerifyToken(loginOut.ChallengeToken); err == nil {
		t.Fatalf("expected VerifyToken to reject MFA challenge token")
	}

	// 4. Complete MFA login using TOTP code
	mfaSession, err := svc.VerifyTwoFactorLogin(ctx, loginOut.ChallengeToken, validCode, SessionMetadata{})
	if err != nil {
		t.Fatalf("VerifyTwoFactorLogin with TOTP failed: %v", err)
	}
	if mfaSession.Auth.AccessToken == "" || !mfaSession.Auth.User.TotpEnabled {
		t.Fatalf("expected valid session with totpEnabled=true")
	}

	// 5. Complete MFA login using single-use backup code, then verify replay rejection
	backupCode := enabledRes.BackupCodes[0]
	if _, err := svc.VerifyTwoFactorLogin(ctx, loginOut.ChallengeToken, backupCode, SessionMetadata{}); err != nil {
		t.Fatalf("VerifyTwoFactorLogin with backup code failed: %v", err)
	}
	if _, err := svc.VerifyTwoFactorLogin(ctx, loginOut.ChallengeToken, backupCode, SessionMetadata{}); !errors.Is(err, ErrInvalidTOTPCode) {
		t.Fatalf("expected replayed backup code to fail with ErrInvalidTOTPCode, got %v", err)
	}

	status, err := svc.GetTwoFactorStatus(ctx, userID)
	if err != nil || !status.Enabled || status.BackupCodesRemaining != 9 {
		t.Fatalf("expected enabled=true and 9 backup codes remaining, got %+v err=%v", status, err)
	}

	// 6. Regenerate backup codes replaces old unused codes
	regen, err := svc.RegenerateBackupCodes(ctx, userID, validCode)
	if err != nil || len(regen.BackupCodes) != 10 {
		t.Fatalf("regenerate backup codes failed: %v", err)
	}
	statusAfterRegen, _ := svc.GetTwoFactorStatus(ctx, userID)
	if statusAfterRegen.BackupCodesRemaining != 10 {
		t.Fatalf("expected 10 remaining backup codes after regenerate, got %d", statusAfterRegen.BackupCodesRemaining)
	}

	// 7. Disable rejects bad password and bad code, succeeds on valid password + code
	if err := svc.DisableTwoFactor(ctx, userID, "wrong-pass", validCode); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials on wrong password, got %v", err)
	}
	if err := svc.DisableTwoFactor(ctx, userID, "superSecret123", validCode); err != nil {
		t.Fatalf("DisableTwoFactor failed: %v", err)
	}
	statusDisabled, _ := svc.GetTwoFactorStatus(ctx, userID)
	if statusDisabled.Enabled || statusDisabled.BackupCodesRemaining != 0 {
		t.Fatalf("expected disabled status and 0 backup codes, got %+v", statusDisabled)
	}
}
