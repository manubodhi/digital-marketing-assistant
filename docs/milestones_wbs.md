# DOC-007: Work Breakdown Structure (WBS) & Milestones

```yaml
id: DOC-007
type: Milestone-WBS-Specification
status: Active
domain: Project Management, Execution Order, Task Breakdown
revision: 2.0
last_updated: 2026-12-01
dependencies: [DOC-001, DOC-002, DOC-003, DOC-004, DOC-005, DOC-006]
```

---

## 1. Master Execution Work Order

To ensure zero rework and strict adherence to invariants, tasks must be executed in this exact sequence:

```mermaid
flowchart LR
    M1["M1: Specs & Design"] --> M2["M2: Scaffolding & DB"]
    M2 --> M3A["M3A: Core Auth, Workspaces & Playwright"]
    M3A --> M3B["M3B: Auth Hardening & Invites"]
    M3B --> M4["M4: Brand Kit & Storage"]
    M4 --> M5["M5: AI Creative Studio (Posters, Copy & Reels)"]
    M5 --> M6["M6: Connection Hub & Social Scheduler"]
    M6 --> M7["M7: Multi-Channel Paid Ads"]
    M7 --> M8["M8: Lead Gen & WhatsApp CRM"]
    M8 --> M9["M9: SEO Suite"]
    M9 --> M10["M10: Unified Analytics & AI Optimizer"]
```

---

## 2. Granular Task Breakdown by Milestone

### Milestone 1: Specifications, Theme & Architecture (COMPLETE)
- [x] **TASK-1.1**: Define technology stack rationale & trade-offs ([DOC-001](file:///Users/manoranjan/Projects/Learning/digital-marketing-assistant/docs/tech_stack_decision.md)).
- [x] **TASK-1.2**: Define backend architecture, state management & invariants ([DOC-002](file:///Users/manoranjan/Projects/Learning/digital-marketing-assistant/docs/architecture_decisions.md)).
- [x] **TASK-1.3**: Establish Topological Knowledge Graph & Graphify Registry ([DOC-003](file:///Users/manoranjan/Projects/Learning/digital-marketing-assistant/docs/GRAPH.md)).
- [x] **TASK-1.4**: Define UI/UX Design System, Theme Tokens & Typography ([DOC-004](file:///Users/manoranjan/Projects/Learning/digital-marketing-assistant/docs/ui_ux_design_system.md)).
- [x] **TASK-1.5**: Author High-Level (HLD) & Low-Level Design (LLD) ([DOC-005](file:///Users/manoranjan/Projects/Learning/digital-marketing-assistant/docs/system_design_hld_lld.md)).
- [x] **TASK-1.6**: Design complete PostgreSQL DDL Schema with constraints ([DOC-006](file:///Users/manoranjan/Projects/Learning/digital-marketing-assistant/docs/database_schema.md)).
- [x] **TASK-1.7**: Establish 7-member Specialized Agent Team & Day-1 Testing Invariant ([AGENTS.md](file:///Users/manoranjan/Projects/Learning/digital-marketing-assistant/AGENTS.md)).

---

### Milestone 2: Scaffolding, Tooling & Database Migrations (COMPLETE)
- [x] **TASK-2.1**: Initialize Go 1.25+ module in `backend/` with standard layout (`cmd/server/main.go`, `internal/platform/`).
- [x] **TASK-2.2**: Set up `sqlc.yaml` and copy initial DDL schema into `backend/sql/schema/001_initial_schema.sql`.
- [x] **TASK-2.3**: Initialize SvelteKit (Svelte 5) project in `frontend/` with Tailwind CSS, Lucide icons, and design tokens from DOC-004.
- [x] **TASK-2.4**: Configure Vitest for frontend unit tests and verify `npm run test` executes cleanly.
- [x] **TASK-2.5**: Set up `api-spec/openapi.yaml` and configure `npm run codegen` (`openapi-typescript`).
- [x] **TASK-2.6**: Configure local PostgreSQL runner (`docker-compose.yml`) and verify DB connection with `pgxpool`.

---

### Milestone 3A: Core Auth, Workspaces & Playwright E2E Baseline (COMPLETE)
- [x] **TASK-3A.1**: Implement `backend/internal/auth` (Register, Login, Argon2id, UUIDv7, JWT) + unit tests in `auth/service_test.go`.
- [x] **TASK-3A.2**: Implement `backend/internal/workspace` (Create, List, Membership RBAC) + unit tests in `workspace/service_test.go`.
- [x] **TASK-3A.3**: Implement JWT Auth & Workspace Guard Middleware (`internal/platform/middleware/`) + unit tests.
- [x] **TASK-3A.4**: Implement Svelte 5 Auth & Workspace Stores (`auth.svelte.ts`, `workspace.svelte.ts`) + Vitest unit tests.
- [x] **TASK-3A.5**: Build Login, Register, WorkspaceSwitcher, and Dashboard Shell UI widgets + fix Tailwind v4 `@theme inline` token compilation.
- [x] **TASK-3A.6**: Align `api-spec/openapi.yaml` ↔ Go DTO JSON tags ↔ typed `client.ts` (`paths`/`components`) and regenerate `types.ts`.
- [x] **TASK-3A.7**: Add dashboard auth redirect guard, workspace-switch route navigation, Light/Dark `ThemeStore` toggle, and `Skeleton` / `EmptyState` baseline widgets (`DOC-004`).
- [x] **TASK-3A.8**: Install `@playwright/test` and add E2E smoke suite (Register → Auto-Workspace → Overview → Opaque Popover check → Theme Toggle → Login/Logout).
- [x] **TASK-3A.9**: Run `security_analyst` audit and `code_reviewer` sign-off before merging `feat/auth-workspaces` to `main`.

---

### Milestone 3B: Auth Hardening, Session Lifecycle & Team Collaboration (COMPLETE)
- [x] **TASK-3B.1**: Implement RFC 6819 Refresh Token Rotation with Token Family Tracking & Reuse Detection (`refresh_token_families`, `refresh_tokens`, `httpOnly` cookie, `/api/v1/auth/refresh`, `/api/v1/auth/logout`) + `client.ts` 401 auto-refresh interceptor.
- [x] **TASK-3B.1b**: Implement Root Session Hydration, `BroadcastChannel('dma_auth')` Cross-Tab Sync & `navigator.locks` Refresh Mutex (`+layout.svelte`, `/`, `/login`, `/register`, `auth.svelte.ts`, `client.ts`) + Vitest & Playwright multi-tab E2E tests.
- [x] **TASK-3B.2**: Implement Email Activation & Forgot/Reset Password (`auth_verification_tokens`, `internal/platform/mailer`, `/verify-email`, `/forgot-password`, `/reset-password` UI + unit tests).
- [x] **TASK-3B.3**: Implement Workspace Member Invitations & RBAC Management (`002_workspace_invitations.sql`, invite/accept/revoke, role change, Team Settings UI).
- [x] **TASK-3B.4**: Implement 2FA (TOTP RFC 6238 with AES-256-GCM encrypted secret + `user_totp_backup_codes`, Security Settings & login 2FA challenge UI).
- [x] **TASK-3B.5**: Implement Google & Facebook OAuth 2.0 Login (`user_identities`, OAuth callback & account linking).
- [x] **TASK-3B.6**: Add Go unit tests, Vitest store tests, Playwright E2E coverage, security audit & code review.

---

### Milestone 4: Brand Kit Studio & Asset Storage (COMPLETE)
- [x] **TASK-4.1**: Implement object storage abstraction (`internal/platform/storage` for local/S3-compatible logo & creative uploads).
- [x] **TASK-4.2**: Implement `backend/internal/brandkit` (Get, Upsert Brand Kit behind `TenantGuard`) + unit tests with mock repo.
- [x] **TASK-4.3**: Implement `frontend/src/lib/stores/brand-kit.svelte.ts` + Vitest tests in `brand-kit.test.ts`.
- [x] **TASK-4.4**: Build UI widgets (`PaletteEditor.svelte`, `LogoUploader.svelte`, `VoiceSelector.svelte`) with DOC-004 skeletons/empty/error states and assemble `routes/(dashboard)/[workspaceId]/brand-kit/+page.svelte`.
- [x] **TASK-4.5**: Add Playwright E2E tests, run QA contract check, security tenant isolation audit & code review.

---

### Milestone 5: AI Creative Studio (Posters, Copy & Reels) (COMPLETE)
- [x] **TASK-5.1**: Add migration `004_creatives_media_and_copy.sql` (`media_type`, `video_url`, `thumbnail_url`, `copy_variants` JSONB) and update `sqlc` queries.
- [x] **TASK-5.2**: Implement AI Prompt & Vision Service in Go (Gemini/Ideogram API with brand colors, logo, and voice) + AI Ad Copy & Hashtag variant generator.
- [x] **TASK-5.3**: Implement image compositing worker (overlaying vector logo, offer text, and CTA onto backgrounds across `1:1`, `4:5`, `9:16`, `16:9`).
- [x] **TASK-5.4**: Implement async Instagram Reels / short-form video generation pipeline and preview player.
- [x] **TASK-5.5**: Build Creative Studio UI (`creatives.svelte.ts`, Festival/Daily presets for Diwali/New Year/Sale, preview canvas, copy variants) + Go/Vitest/Playwright E2E tests.
- [x] **TASK-5.6**: Implement encrypted BYOK Workspace AI Provider Keys (`005_workspace_ai_configs.sql`, AES-256-GCM storage, runtime per-workspace Gemini/Ideogram resolution with platform fallback, and Creative Studio BYOK UI).

---

### Milestone 6: Account Connection Hub & Organic Social Scheduler (COMPLETE)
- [x] **TASK-6.1**: Implement Account Connection Hub (`/connections`) for **Meta (Facebook Pages)**, **Instagram Business**, **Google Ads**, and **WhatsApp Business Cloud API** (`social_accounts` encrypted tokens).
- [x] **TASK-6.2**: Implement Token Status & Expiry Monitoring (health badges, refresh alerts, reconnect/disconnect endpoints).
- [x] **TASK-6.3**: Add migration `006_scheduler_enhancements.sql` (`social_account_id`, `caption_override`, `external_post_id`, `retry_count`, `next_retry_at`) and Go background scheduler worker with retry backoff.
- [x] **TASK-6.4**: Build Visual Social Calendar UI (`routes/(dashboard)/[workspaceId]/calendar/+page.svelte`, `calendar.svelte.ts`) + unit & Playwright E2E tests.

---

### Milestone 7: Multi-Channel Paid Ad Launcher (COMPLETE)
- [x] **TASK-7.1**: Implement `backend/internal/campaigns` behind `TenantGuard` supporting **Meta Ads** (Traffic, Lead Gen), **Google Ads** (Search & PMax), and **WhatsApp Ads / Click-to-WhatsApp** (greeting templates) + migration `007_campaigns_targeting.sql`.
- [x] **TASK-7.2**: Build Campaign Builder, budget/audience selector, and pause/resume controls in `routes/(dashboard)/[workspaceId]/campaigns/+page.svelte` (`campaigns.svelte.ts`).
- [x] **TASK-7.3**: Add provider mock contract tests, Vitest tests, Playwright E2E tests, and security audit.

---

### Milestone 8: Lead Generation Webhooks & WhatsApp CRM (COMPLETE)
- [x] **TASK-8.1**: Add migration `008_leads_crm.sql` (`leads`, `lead_activities`, `whatsapp_auto_replies`, `webhook_events`).
- [x] **TASK-8.2**: Implement Meta Instant Lead Form webhook (`GET` verify + `POST` `X-Hub-Signature-256` signature validation + tenant routing).
- [x] **TASK-8.3**: Implement WhatsApp Cloud API instant lead notifications & configurable auto-replies.
- [x] **TASK-8.4**: Build Incoming Leads CRM Table UI (`routes/(dashboard)/[workspaceId]/leads/+page.svelte`) with status pipeline, filtering, and CSV export + tests.

---

### Milestone 9: SEO Optimization Suite (COMPLETE)
- [x] **TASK-9.1**: Add migration `009_seo_suite.sql` (`seo_keywords`, `seo_articles`).
- [x] **TASK-9.2**: Implement `backend/internal/seo` domain: Keyword Scout, AI Blog/Article Generator (brand-voice aligned), and On-Page SEO Checklist & Scorer.
- [x] **TASK-9.3**: Build SEO Studio UI (`routes/(dashboard)/[workspaceId]/seo/+page.svelte`, `seo.svelte.ts`) + unit & Playwright E2E tests.

---

### Milestone 10: Unified Analytics Dashboard & Autonomous AI Optimizer (COMPLETE)
- [x] **TASK-10.1**: Add migration `010_analytics_optimizer.sql` (`campaign_metrics_daily`, `ai_recommendations`) and background metrics sync worker across Meta, Google, WhatsApp, Organic, and Leads.
- [x] **TASK-10.2**: Replace static `/overview` placeholders with live Unified Analytics Dashboard (spend, CTR, CPL, ROAS, engagement, date filters, export).
- [x] **TASK-10.3**: Implement Autonomous AI Optimizer (ad fatigue/anomaly detection, budget & creative recommendations with approve/dismiss or auto-rules).
- [x] **TASK-10.4**: Execute full regression suite (Go + Vitest + Playwright E2E), security audit, and final code review.
