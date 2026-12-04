package leads

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/social"
)

var (
	ErrLeadNotFound            = errors.New("lead not found")
	ErrInvalidLeadStatus       = errors.New("invalid lead status")
	ErrInvalidLeadSource       = errors.New("invalid lead source")
	ErrInvalidTriggerSource    = errors.New("invalid auto-reply trigger source")
	ErrMissingContactInfo      = errors.New("lead must include at least fullName, email, or phone")
	ErrInvalidWebhookSignature = errors.New("invalid webhook signature")
	ErrWebhookNotConfigured    = errors.New("meta webhook verification is not configured")
	ErrWhatsAppUnavailable     = errors.New("whatsapp messaging is disabled or not connected")
	ErrMissingPhone            = errors.New("lead does not have a phone number")
	ErrEmptyMessage            = errors.New("message body is required")
)

const defaultGreetingTemplate = "Hi {{name}}, thanks for reaching out! Our team will contact you shortly."

type CredentialsResolver interface {
	ResolveDecryptedCredentials(ctx context.Context, workspaceID uuid.UUID, connectionID *uuid.UUID, platform string) (accountID string, accessToken string, err error)
}

type Service struct {
	repo        Repository
	creds       CredentialsResolver
	wa          social.WhatsAppMessenger
	verifyToken string
	appSecret   string
}

func NewService(
	repo Repository,
	creds CredentialsResolver,
	wa social.WhatsAppMessenger,
	verifyToken string,
	appSecret string,
) *Service {
	return &Service{
		repo:        repo,
		creds:       creds,
		wa:          wa,
		verifyToken: strings.TrimSpace(verifyToken),
		appSecret:   strings.TrimSpace(appSecret),
	}
}

type LeadDTO struct {
	ID             string `json:"id"`
	WorkspaceID    string `json:"workspaceId"`
	CampaignID     string `json:"campaignId,omitempty"`
	Source         string `json:"source"`
	ExternalLeadID string `json:"externalLeadId,omitempty"`
	FullName       string `json:"fullName"`
	Email          string `json:"email"`
	Phone          string `json:"phone"`
	Status         string `json:"status"`
	Notes          string `json:"notes"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
}

type LeadActivityDTO struct {
	ID           string         `json:"id"`
	LeadID       string         `json:"leadId"`
	ActivityType string         `json:"activityType"`
	Description  string         `json:"description"`
	Metadata     map[string]any `json:"metadata,omitempty"`
	CreatedAt    string         `json:"createdAt"`
}

type LeadDetailDTO struct {
	Lead       LeadDTO           `json:"lead"`
	Activities []LeadActivityDTO `json:"activities"`
}

type WhatsAppAutoReplyDTO struct {
	WorkspaceID      string `json:"workspaceId"`
	IsEnabled        bool   `json:"isEnabled"`
	TriggerSource    string `json:"triggerSource"`
	GreetingTemplate string `json:"greetingTemplate"`
	NotifyPhone      string `json:"notifyPhone"`
	UpdatedAt        string `json:"updatedAt,omitempty"`
}

type CreateLeadInput struct {
	CampaignID string `json:"campaignId,omitempty"`
	Source     string `json:"source"`
	FullName   string `json:"fullName"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Notes      string `json:"notes"`
}

type UpdateLeadInput struct {
	Status string  `json:"status"`
	Notes  *string `json:"notes"`
}

type SendWhatsAppInput struct {
	Message string `json:"message"`
}

type UpsertAutoReplyInput struct {
	IsEnabled        bool   `json:"isEnabled"`
	TriggerSource    string `json:"triggerSource"`
	GreetingTemplate string `json:"greetingTemplate"`
	NotifyPhone      string `json:"notifyPhone"`
}

type WebhookProcessResult struct {
	Processed int `json:"processed"`
	Skipped   int `json:"skipped"`
	Unmatched int `json:"unmatched"`
}

func (s *Service) List(ctx context.Context, workspaceID uuid.UUID, status, source, search string) ([]LeadDTO, error) {
	status = strings.TrimSpace(strings.ToLower(status))
	if status != "" && !isValidStatus(status) {
		return nil, ErrInvalidLeadStatus
	}
	source = strings.TrimSpace(strings.ToLower(source))
	if source != "" && !isValidSource(source) {
		return nil, ErrInvalidLeadSource
	}

	rows, err := s.repo.ListLeads(ctx, workspaceID, status, source, strings.TrimSpace(search))
	if err != nil {
		return nil, err
	}
	out := make([]LeadDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toLeadDTO(row))
	}
	return out, nil
}

func (s *Service) GetDetail(ctx context.Context, workspaceID, leadID uuid.UUID) (*LeadDetailDTO, error) {
	row, err := s.repo.GetLeadByID(ctx, leadID, workspaceID)
	if err != nil {
		return nil, err
	}
	acts, err := s.repo.ListLeadActivities(ctx, leadID, workspaceID)
	if err != nil {
		return nil, err
	}
	actDTOs := make([]LeadActivityDTO, 0, len(acts))
	for _, a := range acts {
		actDTOs = append(actDTOs, toActivityDTO(a))
	}
	return &LeadDetailDTO{
		Lead:       toLeadDTO(*row),
		Activities: actDTOs,
	}, nil
}

func (s *Service) CreateManual(ctx context.Context, workspaceID uuid.UUID, input CreateLeadInput) (*LeadDTO, error) {
	source := strings.TrimSpace(strings.ToLower(input.Source))
	if source == "" {
		source = "manual"
	}
	if !isValidSource(source) {
		return nil, ErrInvalidLeadSource
	}
	fullName := strings.TrimSpace(input.FullName)
	email := strings.TrimSpace(input.Email)
	phone := strings.TrimSpace(input.Phone)
	if fullName == "" && email == "" && phone == "" {
		return nil, ErrMissingContactInfo
	}

	var campUUID *uuid.UUID
	if strings.TrimSpace(input.CampaignID) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(input.CampaignID))
		if err == nil {
			campUUID = &parsed
		}
	}

	leadID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	row, err := s.repo.CreateLead(ctx, db.CreateLeadParams{
		ID:             database.UUIDToPgtype(leadID),
		WorkspaceID:    database.UUIDToPgtype(workspaceID),
		CampaignID:     nullableUUID(campUUID),
		Source:         source,
		ExternalLeadID: "",
		FullName:       fullName,
		Email:          email,
		Phone:          phone,
		Status:         "new",
		Notes:          strings.TrimSpace(input.Notes),
		RawPayload:     []byte(`{}`),
	})
	if err != nil {
		return nil, err
	}

	s.recordActivity(ctx, leadID, workspaceID, "manual_created", fmt.Sprintf("Lead created manually (%s)", source), nil)
	s.triggerWhatsAppAutomation(ctx, workspaceID, *row)

	dto := toLeadDTO(*row)
	return &dto, nil
}

func (s *Service) Update(ctx context.Context, workspaceID, leadID uuid.UUID, input UpdateLeadInput) (*LeadDTO, error) {
	status := strings.TrimSpace(strings.ToLower(input.Status))
	if status != "" && !isValidStatus(status) {
		return nil, ErrInvalidLeadStatus
	}

	existing, err := s.repo.GetLeadByID(ctx, leadID, workspaceID)
	if err != nil {
		return nil, err
	}

	hasNotes := input.Notes != nil
	notesVal := ""
	if hasNotes {
		notesVal = strings.TrimSpace(*input.Notes)
	}

	updated, err := s.repo.UpdateLead(ctx, db.UpdateLeadParams{
		ID:          database.UUIDToPgtype(leadID),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		Column3:     status,
		Column4:     hasNotes,
		Notes:       notesVal,
	})
	if err != nil {
		return nil, err
	}

	if status != "" && status != existing.Status {
		s.recordActivity(ctx, leadID, workspaceID, "status_changed",
			fmt.Sprintf("Pipeline stage changed from %s to %s", existing.Status, status),
			map[string]any{"from": existing.Status, "to": status},
		)
	}
	if hasNotes && notesVal != existing.Notes {
		s.recordActivity(ctx, leadID, workspaceID, "note_added", "Lead notes updated", nil)
	}

	dto := toLeadDTO(*updated)
	return &dto, nil
}

func (s *Service) Delete(ctx context.Context, workspaceID, leadID uuid.UUID) error {
	n, err := s.repo.DeleteLead(ctx, leadID, workspaceID)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrLeadNotFound
	}
	return nil
}

func (s *Service) ExportCSV(ctx context.Context, workspaceID uuid.UUID, status, source, search string) ([]byte, error) {
	items, err := s.List(ctx, workspaceID, status, source, search)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"ID", "Full Name", "Email", "Phone", "Source", "Status", "Notes", "Created At"})
	for _, item := range items {
		_ = w.Write([]string{
			sanitizeCSVCell(item.ID),
			sanitizeCSVCell(item.FullName),
			sanitizeCSVCell(item.Email),
			sanitizeCSVCell(item.Phone),
			sanitizeCSVCell(item.Source),
			sanitizeCSVCell(item.Status),
			sanitizeCSVCell(item.Notes),
			sanitizeCSVCell(item.CreatedAt),
		})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *Service) SendWhatsAppMessage(ctx context.Context, workspaceID, leadID uuid.UUID, message string) (*LeadActivityDTO, error) {
	msg := strings.TrimSpace(message)
	if msg == "" {
		return nil, ErrEmptyMessage
	}
	if s.wa == nil {
		return nil, ErrWhatsAppUnavailable
	}
	lead, err := s.repo.GetLeadByID(ctx, leadID, workspaceID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(lead.Phone) == "" {
		return nil, ErrMissingPhone
	}
	phoneNumberID, accessToken, err := s.creds.ResolveDecryptedCredentials(ctx, workspaceID, nil, "whatsapp")
	if err != nil {
		return nil, ErrWhatsAppUnavailable
	}

	waMsgID, err := s.wa.SendText(ctx, phoneNumberID, accessToken, lead.Phone, msg)
	if err != nil {
		return nil, err
	}
	act := s.recordActivity(ctx, leadID, workspaceID, "whatsapp_outbound", msg, map[string]any{
		"messageId": waMsgID,
		"to":        lead.Phone,
	})
	if act == nil {
		return nil, errors.New("failed to record activity")
	}
	dto := toActivityDTO(*act)
	return &dto, nil
}

func (s *Service) GetAutoReply(ctx context.Context, workspaceID uuid.UUID) (*WhatsAppAutoReplyDTO, error) {
	row, err := s.repo.GetWhatsAppAutoReply(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return &WhatsAppAutoReplyDTO{
			WorkspaceID:      workspaceID.String(),
			IsEnabled:        false,
			TriggerSource:    "all",
			GreetingTemplate: defaultGreetingTemplate,
			NotifyPhone:      "",
		}, nil
	}
	dto := toAutoReplyDTO(*row)
	return &dto, nil
}

func (s *Service) UpsertAutoReply(ctx context.Context, workspaceID uuid.UUID, input UpsertAutoReplyInput) (*WhatsAppAutoReplyDTO, error) {
	trigger := strings.TrimSpace(strings.ToLower(input.TriggerSource))
	if trigger == "" {
		trigger = "all"
	}
	if !isValidTriggerSource(trigger) {
		return nil, ErrInvalidTriggerSource
	}
	tmpl := strings.TrimSpace(input.GreetingTemplate)
	if tmpl == "" {
		tmpl = defaultGreetingTemplate
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	row, err := s.repo.UpsertWhatsAppAutoReply(ctx, db.UpsertWhatsAppAutoReplyParams{
		ID:               database.UUIDToPgtype(id),
		WorkspaceID:      database.UUIDToPgtype(workspaceID),
		IsEnabled:        input.IsEnabled,
		TriggerSource:    trigger,
		GreetingTemplate: tmpl,
		NotifyPhone:      strings.TrimSpace(input.NotifyPhone),
	})
	if err != nil {
		return nil, err
	}
	dto := toAutoReplyDTO(*row)
	return &dto, nil
}

// VerifyMetaWebhook validates Meta's GET hub.challenge subscription request.
func (s *Service) VerifyMetaWebhook(mode, verifyToken, challenge string) (string, error) {
	if s.verifyToken == "" {
		return "", ErrWebhookNotConfigured
	}
	if mode != "subscribe" {
		return "", ErrInvalidWebhookSignature
	}
	if subtle.ConstantTimeCompare([]byte(verifyToken), []byte(s.verifyToken)) != 1 {
		return "", ErrInvalidWebhookSignature
	}
	return challenge, nil
}

type metaWebhookPayload struct {
	Object string `json:"object"`
	Entry  []struct {
		ID      string `json:"id"`
		Time    int64  `json:"time"`
		Changes []struct {
			Field string          `json:"field"`
			Value json.RawMessage `json:"value"`
		} `json:"changes"`
	} `json:"entry"`
}

type metaLeadgenValue struct {
	LeadgenID   string `json:"leadgen_id"`
	PageID      string `json:"page_id"`
	FormID      string `json:"form_id"`
	AdID        string `json:"ad_id"`
	CreatedTime int64  `json:"created_time"`
	FieldData   []any  `json:"field_data"`
	FullName    string `json:"full_name"`
	Email       string `json:"email"`
	Phone       string `json:"phone_number"`
}

// HandleMetaLeadWebhook verifies X-Hub-Signature-256, routes by page_id to the tenant workspace,
// ingests leads idempotently, and triggers WhatsApp auto-replies/notifications.
func (s *Service) HandleMetaLeadWebhook(ctx context.Context, signatureHeader string, rawBody []byte) (*WebhookProcessResult, error) {
	if s.appSecret == "" {
		return nil, ErrWebhookNotConfigured
	}
	if !verifyMetaSignature(s.appSecret, signatureHeader, rawBody) {
		return nil, ErrInvalidWebhookSignature
	}

	var payload metaWebhookPayload
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		return nil, err
	}

	result := &WebhookProcessResult{}
	for _, entry := range payload.Entry {
		for _, change := range entry.Changes {
			if change.Field != "leadgen" {
				continue
			}
			var val metaLeadgenValue
			if err := json.Unmarshal(change.Value, &val); err != nil {
				continue
			}
			pageID := strings.TrimSpace(val.PageID)
			if pageID == "" {
				pageID = strings.TrimSpace(entry.ID)
			}
			extID := strings.TrimSpace(val.LeadgenID)

			// Idempotency check
			if extID != "" {
				existingEvt, err := s.repo.GetWebhookEventByExternalID(ctx, "meta", extID)
				if err == nil && existingEvt != nil {
					result.Skipped++
					continue
				}
			}

			acct, err := s.repo.FindConnectedAccountByPlatformAccountID(ctx, "meta", pageID)
			if err != nil {
				return nil, err
			}
			if acct == nil {
				result.Unmatched++
				s.recordWebhookEvent(ctx, nil, "meta", "leadgen", extID, "unmatched", change.Value, "no connected meta page found")
				continue
			}

			wsID := uuid.UUID(acct.WorkspaceID.Bytes)
			fullName := strings.TrimSpace(val.FullName)
			email := strings.TrimSpace(val.Email)
			phone := strings.TrimSpace(val.Phone)

			if len(val.FieldData) > 0 {
				var rawMap map[string]any
				_ = json.Unmarshal(change.Value, &rawMap)
				extracted := social.ExtractFieldData(rawMap)
				if fullName == "" {
					fullName = extracted.FullName
				}
				if email == "" {
					email = extracted.Email
				}
				if phone == "" {
					phone = extracted.Phone
				}
			} else if s.wa != nil && s.creds != nil && extID != "" {
				if _, tok, err := s.creds.ResolveDecryptedCredentials(ctx, wsID, nil, "meta"); err == nil && tok != "" {
					if fetched, err := s.wa.FetchMetaLead(ctx, extID, tok); err == nil && fetched != nil {
						if fullName == "" {
							fullName = fetched.FullName
						}
						if email == "" {
							email = fetched.Email
						}
						if phone == "" {
							phone = fetched.Phone
						}
					}
				}
			}

			if extID != "" {
				if existingLead, err := s.repo.GetLeadByExternalID(ctx, wsID, "meta_lead_form", extID); err == nil && existingLead != nil {
					result.Skipped++
					continue
				}
			}

			leadID, err := uuid.NewV7()
			if err != nil {
				return nil, err
			}
			leadRow, err := s.repo.CreateLead(ctx, db.CreateLeadParams{
				ID:             database.UUIDToPgtype(leadID),
				WorkspaceID:    acct.WorkspaceID,
				CampaignID:     pgtype.UUID{},
				Source:         "meta_lead_form",
				ExternalLeadID: extID,
				FullName:       fullName,
				Email:          email,
				Phone:          phone,
				Status:         "new",
				Notes:          "",
				RawPayload:     change.Value,
			})
			if err != nil {
				s.recordWebhookEvent(ctx, &acct.WorkspaceID, "meta", "leadgen", extID, "failed", change.Value, err.Error())
				return nil, err
			}

			s.recordWebhookEvent(ctx, &acct.WorkspaceID, "meta", "leadgen", extID, "processed", change.Value, "")
			s.recordActivity(ctx, leadID, wsID, "webhook_received", "Captured from Meta Instant Lead Form", map[string]any{
				"pageId": pageID,
				"formId": val.FormID,
				"adId":   val.AdID,
			})
			s.triggerWhatsAppAutomation(ctx, wsID, *leadRow)
			result.Processed++
		}
	}

	return result, nil
}

func (s *Service) triggerWhatsAppAutomation(ctx context.Context, workspaceID uuid.UUID, lead db.Lead) {
	if s.wa == nil || s.creds == nil {
		return
	}
	cfg, err := s.repo.GetWhatsAppAutoReply(ctx, workspaceID)
	if err != nil || cfg == nil || !cfg.IsEnabled {
		return
	}
	if cfg.TriggerSource != "all" && cfg.TriggerSource != lead.Source {
		return
	}

	phoneNumberID, accessToken, err := s.creds.ResolveDecryptedCredentials(ctx, workspaceID, nil, "whatsapp")
	if err != nil {
		return
	}

	leadID := uuid.UUID(lead.ID.Bytes)
	displayName := strings.TrimSpace(lead.FullName)
	if displayName == "" {
		displayName = "there"
	}

	if strings.TrimSpace(lead.Phone) != "" {
		body := strings.ReplaceAll(cfg.GreetingTemplate, "{{name}}", displayName)
		if msgID, err := s.wa.SendText(ctx, phoneNumberID, accessToken, lead.Phone, body); err == nil {
			s.recordActivity(ctx, leadID, workspaceID, "whatsapp_auto_reply", body, map[string]any{
				"messageId": msgID,
				"to":        lead.Phone,
			})
		}
	}

	if strings.TrimSpace(cfg.NotifyPhone) != "" {
		alert := fmt.Sprintf("New %s lead: %s (%s / %s)", lead.Source, displayName, lead.Phone, lead.Email)
		if msgID, err := s.wa.SendText(ctx, phoneNumberID, accessToken, cfg.NotifyPhone, alert); err == nil {
			s.recordActivity(ctx, leadID, workspaceID, "whatsapp_notification", alert, map[string]any{
				"messageId": msgID,
				"to":        cfg.NotifyPhone,
			})
		}
	}
}

func (s *Service) recordActivity(ctx context.Context, leadID, workspaceID uuid.UUID, actType, desc string, meta map[string]any) *db.LeadActivity {
	id, err := uuid.NewV7()
	if err != nil {
		return nil
	}
	metaBytes := []byte(`{}`)
	if meta != nil {
		if b, err := json.Marshal(meta); err == nil {
			metaBytes = b
		}
	}
	row, err := s.repo.CreateLeadActivity(ctx, db.CreateLeadActivityParams{
		ID:           database.UUIDToPgtype(id),
		LeadID:       database.UUIDToPgtype(leadID),
		WorkspaceID:  database.UUIDToPgtype(workspaceID),
		ActivityType: actType,
		Description:  desc,
		Metadata:     metaBytes,
	})
	if err != nil {
		return nil
	}
	return row
}

func (s *Service) recordWebhookEvent(ctx context.Context, wsID *pgtype.UUID, provider, eventType, extID, status string, payload json.RawMessage, errMsg string) {
	id, err := uuid.NewV7()
	if err != nil {
		return
	}
	var ws pgtype.UUID
	if wsID != nil {
		ws = *wsID
	}
	if len(payload) == 0 {
		payload = []byte(`{}`)
	}
	_, _ = s.repo.CreateWebhookEvent(ctx, db.CreateWebhookEventParams{
		ID:              database.UUIDToPgtype(id),
		WorkspaceID:     ws,
		Provider:        provider,
		EventType:       eventType,
		ExternalEventID: extID,
		Status:          status,
		Payload:         payload,
		ErrorMessage:    errMsg,
		ProcessedAt:     pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	})
}

func verifyMetaSignature(appSecret, header string, body []byte) bool {
	if !strings.HasPrefix(header, "sha256=") {
		return false
	}
	sigHex := strings.TrimPrefix(header, "sha256=")
	sigBytes, err := hex.DecodeString(sigHex)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(appSecret))
	mac.Write(body)
	expected := mac.Sum(nil)
	return hmac.Equal(sigBytes, expected)
}

func sanitizeCSVCell(v string) string {
	if v == "" {
		return ""
	}
	switch v[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + v
	default:
		return v
	}
}

func isValidStatus(s string) bool {
	switch s {
	case "new", "contacted", "qualified", "converted", "lost":
		return true
	default:
		return false
	}
}

func isValidSource(s string) bool {
	switch s {
	case "meta_lead_form", "whatsapp", "google_ads", "manual":
		return true
	default:
		return false
	}
}

func isValidTriggerSource(s string) bool {
	switch s {
	case "all", "meta_lead_form", "whatsapp", "manual":
		return true
	default:
		return false
	}
}

func toLeadDTO(row db.Lead) LeadDTO {
	dto := LeadDTO{
		ID:             uuid.UUID(row.ID.Bytes).String(),
		WorkspaceID:    uuid.UUID(row.WorkspaceID.Bytes).String(),
		Source:         row.Source,
		ExternalLeadID: row.ExternalLeadID,
		FullName:       row.FullName,
		Email:          row.Email,
		Phone:          row.Phone,
		Status:         row.Status,
		Notes:          row.Notes,
		CreatedAt:      row.CreatedAt.Time.UTC().Format(time.RFC3339),
		UpdatedAt:      row.UpdatedAt.Time.UTC().Format(time.RFC3339),
	}
	if row.CampaignID.Valid {
		dto.CampaignID = uuid.UUID(row.CampaignID.Bytes).String()
	}
	return dto
}

func toActivityDTO(row db.LeadActivity) LeadActivityDTO {
	var meta map[string]any
	if len(row.Metadata) > 0 {
		_ = json.Unmarshal(row.Metadata, &meta)
	}
	return LeadActivityDTO{
		ID:           uuid.UUID(row.ID.Bytes).String(),
		LeadID:       uuid.UUID(row.LeadID.Bytes).String(),
		ActivityType: row.ActivityType,
		Description:  row.Description,
		Metadata:     meta,
		CreatedAt:    row.CreatedAt.Time.UTC().Format(time.RFC3339),
	}
}

func toAutoReplyDTO(row db.WhatsappAutoReply) WhatsAppAutoReplyDTO {
	return WhatsAppAutoReplyDTO{
		WorkspaceID:      uuid.UUID(row.WorkspaceID.Bytes).String(),
		IsEnabled:        row.IsEnabled,
		TriggerSource:    row.TriggerSource,
		GreetingTemplate: row.GreetingTemplate,
		NotifyPhone:      row.NotifyPhone,
		UpdatedAt:        row.UpdatedAt.Time.UTC().Format(time.RFC3339),
	}
}
