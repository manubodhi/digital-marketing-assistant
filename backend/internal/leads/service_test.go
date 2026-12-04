package leads

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/social"
)

type mockRepo struct {
	leads       map[uuid.UUID]db.Lead
	activities  map[uuid.UUID][]db.LeadActivity
	autoReplies map[uuid.UUID]db.WhatsappAutoReply
	accounts    map[string]db.SocialAccount
	webhooks    map[string]db.WebhookEvent
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		leads:       make(map[uuid.UUID]db.Lead),
		activities:  make(map[uuid.UUID][]db.LeadActivity),
		autoReplies: make(map[uuid.UUID]db.WhatsappAutoReply),
		accounts:    make(map[string]db.SocialAccount),
		webhooks:    make(map[string]db.WebhookEvent),
	}
}

func (m *mockRepo) ListLeads(_ context.Context, workspaceID uuid.UUID, status, source, search string) ([]db.Lead, error) {
	var out []db.Lead
	for _, l := range m.leads {
		if uuid.UUID(l.WorkspaceID.Bytes) != workspaceID {
			continue
		}
		if status != "" && l.Status != status {
			continue
		}
		if source != "" && l.Source != source {
			continue
		}
		if search != "" {
			q := strings.ToLower(search)
			if !strings.Contains(strings.ToLower(l.FullName), q) &&
				!strings.Contains(strings.ToLower(l.Email), q) &&
				!strings.Contains(strings.ToLower(l.Phone), q) {
				continue
			}
		}
		out = append(out, l)
	}
	return out, nil
}

func (m *mockRepo) GetLeadByID(_ context.Context, id, workspaceID uuid.UUID) (*db.Lead, error) {
	l, ok := m.leads[id]
	if !ok || uuid.UUID(l.WorkspaceID.Bytes) != workspaceID {
		return nil, ErrLeadNotFound
	}
	return &l, nil
}

func (m *mockRepo) GetLeadByExternalID(_ context.Context, workspaceID uuid.UUID, source, externalLeadID string) (*db.Lead, error) {
	for _, l := range m.leads {
		if uuid.UUID(l.WorkspaceID.Bytes) == workspaceID && l.Source == source && l.ExternalLeadID == externalLeadID {
			copyL := l
			return &copyL, nil
		}
	}
	return nil, ErrLeadNotFound
}

func (m *mockRepo) CreateLead(_ context.Context, params db.CreateLeadParams) (*db.Lead, error) {
	now := pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	row := db.Lead{
		ID:             params.ID,
		WorkspaceID:    params.WorkspaceID,
		CampaignID:     params.CampaignID,
		Source:         params.Source,
		ExternalLeadID: params.ExternalLeadID,
		FullName:       params.FullName,
		Email:          params.Email,
		Phone:          params.Phone,
		Status:         params.Status,
		Notes:          params.Notes,
		RawPayload:     params.RawPayload,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	m.leads[uuid.UUID(params.ID.Bytes)] = row
	return &row, nil
}

func (m *mockRepo) UpdateLead(_ context.Context, params db.UpdateLeadParams) (*db.Lead, error) {
	id := uuid.UUID(params.ID.Bytes)
	l, ok := m.leads[id]
	if !ok || uuid.UUID(l.WorkspaceID.Bytes) != uuid.UUID(params.WorkspaceID.Bytes) {
		return nil, ErrLeadNotFound
	}
	if params.Column3 != "" {
		l.Status = params.Column3
	}
	if params.Column4 {
		l.Notes = params.Notes
	}
	l.UpdatedAt = pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	m.leads[id] = l
	return &l, nil
}

func (m *mockRepo) DeleteLead(_ context.Context, id, workspaceID uuid.UUID) (int64, error) {
	l, ok := m.leads[id]
	if !ok || uuid.UUID(l.WorkspaceID.Bytes) != workspaceID {
		return 0, nil
	}
	delete(m.leads, id)
	return 1, nil
}

func (m *mockRepo) ListLeadActivities(_ context.Context, leadID, workspaceID uuid.UUID) ([]db.LeadActivity, error) {
	var out []db.LeadActivity
	for _, a := range m.activities[leadID] {
		if uuid.UUID(a.WorkspaceID.Bytes) == workspaceID {
			out = append(out, a)
		}
	}
	return out, nil
}

func (m *mockRepo) CreateLeadActivity(_ context.Context, params db.CreateLeadActivityParams) (*db.LeadActivity, error) {
	row := db.LeadActivity{
		ID:           params.ID,
		LeadID:       params.LeadID,
		WorkspaceID:  params.WorkspaceID,
		ActivityType: params.ActivityType,
		Description:  params.Description,
		Metadata:     params.Metadata,
		CreatedAt:    pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	}
	lid := uuid.UUID(params.LeadID.Bytes)
	m.activities[lid] = append(m.activities[lid], row)
	return &row, nil
}

func (m *mockRepo) GetWhatsAppAutoReply(_ context.Context, workspaceID uuid.UUID) (*db.WhatsappAutoReply, error) {
	cfg, ok := m.autoReplies[workspaceID]
	if !ok {
		return nil, nil
	}
	return &cfg, nil
}

func (m *mockRepo) UpsertWhatsAppAutoReply(_ context.Context, params db.UpsertWhatsAppAutoReplyParams) (*db.WhatsappAutoReply, error) {
	wsID := uuid.UUID(params.WorkspaceID.Bytes)
	row := db.WhatsappAutoReply{
		ID:               params.ID,
		WorkspaceID:      params.WorkspaceID,
		IsEnabled:        params.IsEnabled,
		TriggerSource:    params.TriggerSource,
		GreetingTemplate: params.GreetingTemplate,
		NotifyPhone:      params.NotifyPhone,
		UpdatedAt:        pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	}
	m.autoReplies[wsID] = row
	return &row, nil
}

func (m *mockRepo) FindConnectedAccountByPlatformAccountID(_ context.Context, platform, accountID string) (*db.SocialAccount, error) {
	acct, ok := m.accounts[platform+":"+accountID]
	if !ok || acct.Status != "connected" {
		return nil, nil
	}
	return &acct, nil
}

func (m *mockRepo) GetWebhookEventByExternalID(_ context.Context, provider, externalEventID string) (*db.WebhookEvent, error) {
	evt, ok := m.webhooks[provider+":"+externalEventID]
	if !ok {
		return nil, nil
	}
	return &evt, nil
}

func (m *mockRepo) CreateWebhookEvent(_ context.Context, params db.CreateWebhookEventParams) (*db.WebhookEvent, error) {
	row := db.WebhookEvent{
		ID:              params.ID,
		WorkspaceID:     params.WorkspaceID,
		Provider:        params.Provider,
		EventType:       params.EventType,
		ExternalEventID: params.ExternalEventID,
		Status:          params.Status,
		Payload:         params.Payload,
		ErrorMessage:    params.ErrorMessage,
		ProcessedAt:     params.ProcessedAt,
	}
	m.webhooks[params.Provider+":"+params.ExternalEventID] = row
	return &row, nil
}

type mockCreds struct {
	accounts map[string]string
}

func (c *mockCreds) ResolveDecryptedCredentials(_ context.Context, _ uuid.UUID, _ *uuid.UUID, platform string) (string, string, error) {
	id, ok := c.accounts[platform]
	if !ok {
		return "", "", errors.New("not connected")
	}
	return id, "mock-token", nil
}

func signMetaPayload(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyMetaWebhook(t *testing.T) {
	svc := NewService(newMockRepo(), nil, nil, "verify-secret-123", "app-secret")

	ch, err := svc.VerifyMetaWebhook("subscribe", "verify-secret-123", "challenge-xyz")
	if err != nil || ch != "challenge-xyz" {
		t.Fatalf("expected challenge-xyz, got (%q, %v)", ch, err)
	}

	if _, err := svc.VerifyMetaWebhook("subscribe", "wrong-token", "challenge-xyz"); !errors.Is(err, ErrInvalidWebhookSignature) {
		t.Fatalf("expected ErrInvalidWebhookSignature, got %v", err)
	}
}

func TestHandleMetaLeadWebhook_TenantRoutingAndWhatsAppAutoReply(t *testing.T) {
	repo := newMockRepo()
	wsID := uuid.New()
	repo.accounts["meta:page-101"] = db.SocialAccount{
		ID:          database.UUIDToPgtype(uuid.New()),
		WorkspaceID: database.UUIDToPgtype(wsID),
		Platform:    "meta",
		AccountID:   "page-101",
		Status:      "connected",
	}

	wa := &social.MockWhatsAppMessenger{}
	creds := &mockCreds{accounts: map[string]string{"whatsapp": "wa-phone-999"}}
	svc := NewService(repo, creds, wa, "verify-tok", "my-app-secret")

	_, err := svc.UpsertAutoReply(context.Background(), wsID, UpsertAutoReplyInput{
		IsEnabled:        true,
		TriggerSource:    "meta_lead_form",
		GreetingTemplate: "Hello {{name}}, welcome!",
		NotifyPhone:      "+15550009999",
	})
	if err != nil {
		t.Fatalf("UpsertAutoReply failed: %v", err)
	}

	payload := []byte(`{
		"object": "page",
		"entry": [{
			"id": "page-101",
			"time": 1700000000,
			"changes": [{
				"field": "leadgen",
				"value": {
					"leadgen_id": "lg-500",
					"page_id": "page-101",
					"form_id": "form-1",
					"field_data": [
						{"name": "full_name", "values": ["Grace Hopper"]},
						{"name": "email", "values": ["grace@navy.mil"]},
						{"name": "phone_number", "values": ["+15551112222"]}
					]
				}
			}]
		}]
	}`)

	// Invalid signature must be rejected
	if _, err := svc.HandleMetaLeadWebhook(context.Background(), "sha256=deadbeef", payload); !errors.Is(err, ErrInvalidWebhookSignature) {
		t.Fatalf("expected ErrInvalidWebhookSignature, got %v", err)
	}

	// Valid signature must ingest lead and trigger WhatsApp greeting + notification
	res, err := svc.HandleMetaLeadWebhook(context.Background(), signMetaPayload("my-app-secret", payload), payload)
	if err != nil {
		t.Fatalf("HandleMetaLeadWebhook failed: %v", err)
	}
	if res.Processed != 1 || res.Skipped != 0 {
		t.Fatalf("unexpected result: %+v", res)
	}

	leads, err := svc.List(context.Background(), wsID, "", "", "")
	if err != nil || len(leads) != 1 {
		t.Fatalf("expected 1 lead, got %d (%v)", len(leads), err)
	}
	if leads[0].FullName != "Grace Hopper" || leads[0].Phone != "+15551112222" {
		t.Fatalf("unexpected lead: %+v", leads[0])
	}
	if len(wa.Sent) != 2 {
		t.Fatalf("expected 2 WhatsApp messages (auto-reply + notification), got %d", len(wa.Sent))
	}
	if wa.Sent[0].ToPhone != "+15551112222" || wa.Sent[0].Body != "Hello Grace Hopper, welcome!" {
		t.Fatalf("unexpected auto-reply: %+v", wa.Sent[0])
	}
	if wa.Sent[1].ToPhone != "+15550009999" {
		t.Fatalf("unexpected notification target: %+v", wa.Sent[1])
	}

	// Duplicate webhook delivery must be idempotent
	res2, err := svc.HandleMetaLeadWebhook(context.Background(), signMetaPayload("my-app-secret", payload), payload)
	if err != nil || res2.Skipped != 1 || res2.Processed != 0 {
		t.Fatalf("expected idempotent skip, got %+v (%v)", res2, err)
	}
}

func TestLeadPipelineAndCSVExport(t *testing.T) {
	repo := newMockRepo()
	wsID := uuid.New()
	svc := NewService(repo, nil, nil, "", "")

	created, err := svc.CreateManual(context.Background(), wsID, CreateLeadInput{
		Source:   "manual",
		FullName: "=cmd|' /C calc'!A0",
		Email:    "test@example.com",
		Phone:    "+15553334444",
	})
	if err != nil {
		t.Fatalf("CreateManual failed: %v", err)
	}

	leadID, _ := uuid.Parse(created.ID)
	notes := "Qualified via phone call"
	updated, err := svc.Update(context.Background(), wsID, leadID, UpdateLeadInput{
		Status: "qualified",
		Notes:  &notes,
	})
	if err != nil || updated.Status != "qualified" {
		t.Fatalf("Update failed: %+v (%v)", updated, err)
	}

	csvBytes, err := svc.ExportCSV(context.Background(), wsID, "", "", "")
	if err != nil {
		t.Fatalf("ExportCSV failed: %v", err)
	}
	csvStr := string(csvBytes)
	if !strings.Contains(csvStr, "'=cmd") {
		t.Fatalf("expected CSV formula neutralization, got:\n%s", csvStr)
	}

	// Cross-tenant isolation check
	otherWS := uuid.New()
	if _, err := svc.GetDetail(context.Background(), otherWS, leadID); !errors.Is(err, ErrLeadNotFound) {
		t.Fatalf("expected ErrLeadNotFound for other workspace, got %v", err)
	}
}
