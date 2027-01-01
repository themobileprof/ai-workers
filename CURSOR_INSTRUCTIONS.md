# MASTER PROMPT: SYNTHETIC STARTUP MULTI-AGENT HUB

## 1. STRATEGIC GOAL & CONTEXT

I am a technical startup founder and a lone developer operating out of Lagos, Nigeria. I use Cursor as my core coding workstation. My goal is to build a highly synchronized, automated multi-agent "synthetic company."

This system must run a hyper-lean office: one company desk, background AI departments, and external channels, with absolute minimal human overhead. Departments do **not** call each other. n8n fans out (and Legal **watch** is a second POST after the primary worker). Humans Accept; workers propose.

## 2. SYSTEM ARCHITECTURE & STACK CONFIGURATION

You have full creative and architectural freedom over how the inner software code patterns are structured, but you must respect the following core infrastructural pillars:

* **Host Environment:** Single Oracle Cloud Infrastructure (OCI) Free-Tier Ubuntu VM (`aarch64`).
* **Hardware Constraints:** Exactly 1 OCPU and 6 GB of RAM. Disk is a custom 50–100 GB OCI boot volume.
* **Orchestration / channels:** **n8n**, self-hosted in Docker. Webhook manager, cron, WhatsApp/Telegram/email, Zoho Books + Paystack client, execution log. Routing lives in Code nodes (not a click-auditable graph). Stay on Node/n8n here — replacing it with a custom Go orchestrator loses webhooks and the execution log this system is built around.
* **System Database:** **PostgreSQL, native on the host** (systemd / apt — **not** a Docker container). n8n stores its backend and execution state here. Local beats a remote free tier (Supabase/Neon) for latency, connection-pool stability, and no cold starts.
* **Office + workers:** A **Go** HTTP service in Docker. This is the company desk (`/admin`, People, Projects, Legal/HR books, community mandates) **and** the LLM department routes. Ops Telegram inbound is Go (`POST /webhook/telegram-ops/webhook`). Academy Telegram inbound is Go (`POST /webhook/telegram-academy/webhook`). n8n still calls `POST /departments/*` and `/internal/v1/*` for WhatsApp, email, cron. Those require `X-Internal-Token`. Do **not** publish `/departments` or `/internal` to the public internet.
* **TLS edge (when a domain exists):** **Caddy** native on the host (Go binary via apt/official repo — **not** a third container). Terminates HTTPS on 443. Public `/` and `/site*` plus **`/admin*`** go to the Go agents process on `127.0.0.1:8000`. n8n editor is **`/home`** (desk iframe; `/n8n/` redirects there). Inbound **`/webhook/telegram-ops*`** and **`/webhook/telegram-academy*`** go to agents. **`/webhook/books-write*`**, **`/webhook/email-outbox*`**, and **`/webhook/ads-place*`** 404 on the public host (Go calls n8n on the Docker network). Other **`/webhook*`** stay on n8n (WhatsApp, Paystack, Fathom). Caddy **allowlists** n8n UI/REST (`/home*`, `/signin*`, `/rest*`, `/assets*`, `/static*`, `/types*`). Do **not** catch-all to n8n. Do **not** set `N8N_PATH`. Do **not** proxy `/departments` or `/internal` to the public internet.

```
External Inputs: WhatsApp / Telegram / Cron / HTTPS webhooks
        │
        ▼
┌──────────────────────────────────────────┐
│  Caddy (host, Go) :443                   │
│  /  /site* → 127.0.0.1:8000 (public)     │
│  /admin* → 127.0.0.1:8000  (desk UI)     │
│  /admin/workflows iframes /home (n8n)    │
│  /webhook/telegram-ops* → 127.0.0.1:8000 │
│  /webhook/telegram-academy* → :8000      │
│  /webhook/books-write* 404 (Go→n8n)      │
│  /webhook/email-outbox* 404 (Go→n8n)     │
│  /webhook/ads-place* 404 (Go→n8n)        │
│  other /webhook* → n8n                   │
│  /home /signin /rest /assets /static → n8n (allowlist, not catch-all)       │
└──────────────────┬───────────────────────┘
                   ▼
┌──────────────────────────────────────────┐
│  n8n  (Docker)                           │
└──────────────────┬───────────────────────┘
                   │ agent-network (internal)
                   ▼
┌──────────────────────────────────────────┐
│  agents  (Go static binary, Docker)      │
│  GET /  /site*  /admin  /departments/*   │
└──────────────────────────────────────────┘

n8n ──TCP 5432──► PostgreSQL n8n (host systemd, not Docker)
agents ──TCP 5432──► PostgreSQL aiworkers (same host cluster, separate role/db)
                  5432 must never be in the OCI security list
```

### Why Go for workers (and not Python / FastAPI)

This VM is RAM-bound. n8n (Node) already owns the expensive slice. The worker must stay tiny.

| Choice | Typical RSS on this box | Verdict |
| --- | --- | --- |
| **Go stdlib/chi, static binary** | ~15–40 MB idle; cap **256 MB** | Default. One process, no interpreter, excellent concurrency for outbound LLM HTTP on 1 OCPU. |
| FastAPI + uvicorn + LiteLLM + Pydantic | ~250–500 MB before first request | Rejected. LiteLLM pulls tiktoken and a 100-provider registry we will never use. Extra workers fight the single OCPU. |
| Python sidecar "just for LiteLLM" | Two runtimes, two failure domains | Rejected. Hybrid is worse than either language alone. |
| Go rewrite of n8n | Months of work, lose visual ops | Rejected. n8n stays. |
| Local LLM (Ollama, etc.) | Multi-GB | Forbidden on this VM. Inference is remote HTTP. |

Python is allowed later **only** as an optional sidecar if a job truly needs a Python-only library (heavy OCR/PDF). That is not v1. Do not pre-create an empty Python service.

LLM provider switching does **not** require LiteLLM. A small Go `Completer` interface with OpenAI / Anthropic / DeepSeek / Gemini clients, selected by `LLM_PROVIDER` plus `DEEPSEEK_API_KEY` / `GEMINI_API_KEY` (or the older `LLM_API_KEY`) in `.env`, is the whole abstraction we need. If the primary text call errors, Go tries the other providers that have keys set (desk Help? guide included). Receipt photos are OCR’d with Gemini (`GEMINI_API_KEY`, default `gemini-3.6-flash`) while chat can stay on DeepSeek.

Build the worker as `CGO_ENABLED=0 GOOS=linux GOARCH=arm64` (this host is Oracle aarch64). **Do not compile on the VM.** CI and `scripts/deploy.sh` cross-compile on GitHub Actions or the laptop; the VM copies `agents/dist/agents` into distroless (`Dockerfile.runtime`). A local `docker compose up --build` may still compile via `agents/Dockerfile` on a machine that can spare RAM. Do not install a Go toolchain on the host.

## 3. CORE CONSIDERATIONS & CONSTRAINTS TO ENFORCE

### A. Memory budget on a 6 GB, 1 OCPU box

This is a **shared** machine, not a dedicated database server. Do not apply "25% of RAM for `shared_buffers`".

| Slice | Limit | Why |
| --- | --- | --- |
| OS + SSH + systemd (+ Caddy later) | ~0.6–0.9 GB | Untouchable |
| PostgreSQL (native) | ~0.4–0.6 GB | `shared_buffers=256MB`, `max_connections=20`, `work_mem=4MB` |
| n8n container | **1536 MB hard cap** | Node is the hungry process |
| Go agents container | **256 MB hard cap** | Plenty for a static binary + a few concurrent LLM calls |
| Headroom / page cache | ~2 GB | OOM safety + outbound LLM HTTP |

**PostgreSQL (host `postgresql.conf`):**

- `shared_buffers = 256MB`
- `work_mem = 4MB`
- `max_connections = 20`
- `maintenance_work_mem = 64MB`
- `effective_cache_size = 512MB`

**n8n pruning (disk, not RAM):**

- `EXECUTIONS_DATA_PRUNE=true`
- `EXECUTIONS_DATA_MAX_AGE=72`
- `EXECUTIONS_DATA_PRUNE_MAX_COUNT=1000`
- Prefer `EXECUTIONS_DATA_SAVE_ON_SUCCESS=none` so successful runs do not pile up.

**Docker:**

- Compose file contains **only n8n and agents**. Postgres is not a compose service. Caddy is not a compose service.
- Isolated bridge `agent-network`. n8n reaches the worker at `http://agents:8000`.
- n8n reaches host Postgres via `host.docker.internal` (`extra_hosts: host.docker.internal:host-gateway`).
- Pin image tags. Never `latest`.
- Do **not** enable n8n queue mode (main + worker + Redis).
- Go worker: **one** process. Do not run a process supervisor with N replicas on 1 OCPU.
- `GOMAXPROCS=1` is acceptable and honest on this CPU.

**Do not install on the host:** Python pip, a Go toolchain, or Node (n8n brings its own Node inside Docker).

### B. Network exposure

- Bootstrap: publish **only** n8n (`5678`). Worker stays on `agent-network` with no `ports:` mapping.
- After Caddy: bind n8n to `127.0.0.1:5678` only; Caddy publishes `443` (and `80` for ACME). Public `/` and `/site*` plus `/admin*` go to agents. Worker **departments** stay unpublished and require `X-Internal-Token` on the Docker network. Inbound n8n URLs **`/webhook*`** (WhatsApp, Telegram) stay at the same public paths. The n8n editor is **`/home`** (`/n8n/` redirects). Caddy allowlists editor/REST paths; it must not catch-all to n8n. Bind agents to `127.0.0.1:8000`.
- Postgres `5432` is host-local + Docker subnet in `pg_hba.conf`. Not in UFW. Not in the OCI Security List / NSG.
- n8n must have authentication enabled from first boot plus a stable `N8N_ENCRYPTION_KEY`.
- Local UFW is not enough on OCI: the **VCN security list / NSG** must allow 22 and 5678 (then 80/443; drop 5678 from the cloud firewall once Caddy owns the edge). Never allow 8000 or 5432.

### C. Localized Nigerian/African context

- **Accounts Agent:** Classifier only. Zoho Books is the ledger (VAT via `tax_id`, bills, invoices, P&L). Paystack collects; Books is AR. Do not recompute tax in Go.
- **Legal Agent:** Nigerian labour basics, CAC structures, CBN / NITDA-oriented compliance flags.
- **Growth Agent:** African / emerging-market grant engines (Google for Startups Accelerator Africa, Tony Elumelu Foundation, USAID) and copy that still reads for international investors.

## 4. THE DEPARTMENT FILES & EXECUTION CONTRACT

Department code lives in Go packages under `internal/departments`. Routing lives in `cmd/server`: one HTTP path per department. Each package classifies the sub-task and calls the LLM `Completer`. Do **not** add another worker process or container — extra departments are extra routes on the same binary.

Every department handler takes `task_description` and `context_data` (JSON object) and returns:

```json
{
  "status": "success" or "failed",
  "output_text": "Comprehensive Markdown formatted text detailing the agent's work/findings.",
  "structured_data": {}
}
```

The worker does **not** share n8n's Postgres database. n8n owns execution state and is the Zoho/Paystack client. Department handlers are request/response (they read desk overlays such as community mandates and Delivery pace). Company desk state (users, **handler desks** assigned one-or-more per person, capabilities, settings, **projects** with committed journey/gate plus an uncommitted proposal, **project dates** (campus training / field / launch until Delivered), **legal drafts** proposed until a human Accepts, **file filings** proposed until a human Accepts (catalog match files itself), **delivery tasks** capped by stage and hours/week, **desk jobs + handler↔worker chat**, **community mandates**, **CRM contacts** (Office → CRM; WhatsApp, info@, and `/crm` upsert, no Accept), **guide asks** from the Help? bot, sessions) lives in a **separate** host Postgres database `aiworkers`, served as HTML from the same Go process at `/admin`. n8n calls `POST /departments/{name}` and internal JSON with `X-Internal-Token`: `GET /internal/v1/community/mandate`, `/internal/v1/community/mandates`, `/internal/v1/whatsapp-accounts`, `/internal/v1/settings`, `/internal/v1/projects`, `/internal/v1/journeys`, `POST /internal/v1/projects/{id}/proposal`, `GET|POST /internal/v1/legal-drafts`, `GET|POST /internal/v1/file-filings`, `POST /internal/v1/file-filings/{id}/placed`, `GET|POST /internal/v1/seo/ga4`, `GET|POST /internal/v1/seo/gsc`, `GET /internal/v1/delivery/context`, `GET /internal/v1/delivery/digest`, `POST /internal/v1/delivery/checkin`, `POST /internal/v1/jobs`, `GET /internal/v1/mail/watchers`, `GET /internal/v1/crm/contacts`. Proposal, legal, and job POSTs do not commit the stamp. Own Delivery check-ins may apply immediately. Chat never stamps Accept. Recruiting is off: onboard on People (hours/week) and a Face seat.

### Layout

```
agents/
  Dockerfile
  go.mod
  cmd/server/main.go
  internal/contract/     # request/response structs
  internal/llm/          # Completer + OpenAI / Anthropic / DeepSeek / Gemini (vision OCR); env keys are text fallbacks
  internal/departments/internalops/
  internal/departments/growth/
  internal/departments/crm/
  internal/departments/productdev/
  internal/departments/community/
  internal/departments/legal/   # parent clerk: TMP templates in git; desk files proposed drafts
  internal/departments/files/    # data-room clerk: classify chat uploads onto a catalog folder. Catalog match files itself; n8n writes Drive. Cannot invent a folder.
  internal/departments/delivery/  # PM: stage caps, pace, assign to People seated on bets. Academy is a bet.
  internal/journeys/       # idea→PMF playbooks (gates). Agent places; desk commits.
  internal/admin/          # company desk HTML + store. Defaults, projects + stages + Dates, legal drafts, growth decks, delivery tasks. Search Console / GA4 snapshots. Onsite SEO is Cursor in the bet repo.
                           # Handler desks: /admin/desks/{slug} jobs + chat. People assigns desks; they appear on that user's sign-in, not Board.
                           # /admin/docs = player sheets (you/owner/bdm/project-face/field/handler) then worker specimens.
                           # Player HTML: steps, flow, do/don't — no JSON. Later-boxes if unwired. Printable. Keep them true to the wire.
                           # Desk Help? bot: guide/handbook.md + guide/faq.md + playbooks. Live questions in Postgres; /admin/guide and /admin/guide/asked.md for Cursor to fold back into faq.md.
```

### Module mapping

1. **`internalops` (Operations Room)**
    - *Accounts:* LLM extracts vendor/amount/currency/email and chooses a Zoho document (`expense` paid, `bill` we owe, `invoice` we raise, `lookup`, `preview`). Extra HTTP route `/departments/accounts`. n8n is the Zoho **and** Paystack client (`books-write` + `paystack-paid`): taxes from `GET /settings/taxes`, invoice total from Books, Paystack amount in kobo from that total, webhook verifies then `POST /customerpayments`. IGetBelle charges (`metadata.product` `igetbelle`, reference `igb_`) are forwarded to the IGetBelle API instead of Books. Paystack allows one webhook; do not point a second one at IGetBelle. Ops Telegram: Go POSTs `http://n8n:5678/webhook/books-write` after the worker; the chat is the audit trail. Customer WhatsApp never writes Books. Do **not** compute VAT/WHT in Go — that duplicates Books. Never put Zoho tokens on the Go worker.
    - *Legal:* Extra HTTP route `/departments/legal` on the same process. Catalog templates in git (NDA, contractor, IP assignment, project face, customer terms) name TheMobileProf Technologies. The worker drafts or flags; `cannot_send` is always true. Desk `/admin/legal` and the project card store **proposed** drafts attached to a project + optional person. Humans Accept. **Telegram ops watch:** after the primary department, n8n calls the same route with `action: watch`. The clerk stays silent on greetings and retail receipts; it appends a Legal note for labour, CAC, NDPR/NITDA, CBN-ish payments, tax process, and contract gotchas. Caution and stop also file a Legal job. Watch does not halt Zoho and does not save a contract row. Not on customer WhatsApp. Do not invent citations, do not file at CAC, do not reuse info@ `/approve`.
    - *Delivery:* Extra HTTP route `/departments/delivery`. Stage on each bet sets max open tasks (parked/killed 0, idea 1, testing 3, selling 5, fundable 4); extras sit on Backlog. Academy is a bet. Pace is `hours_per_week` on People. Seat on Face to onboard. Worker proposes plans; they write after a delay unless Turn away. Fathom webhook `pm-notes` is the same proposed plan (n8n verifies HMAC; Go never holds the Fathom secret). Overlay includes `upcoming_events` from each bet’s Dates tab and `invitees` from the calendar. Ops Telegram field reportage (a paragraph about a visit, training, partner, or spend) routes to Delivery even over a sticky Accounts desk or an attached PDF. Go logs the narrative, matches open tasks by title, upserts CRM without inventing email or phone, inserts Dates, appends Card notes, and files spend as a proposed Accounts job. Chat never posts Zoho from a mixed report, never Accepts, and never asks for `done 1`. `/approve` is not Accept. The 08:30 Lagos ping is one card: tasks + Coming up + (owner/BDM) CRM due. A plain reply to that card is Delivery on the ops Telegram assistant.
    - *Grant Hunting:* Startup metadata vs grant eligibility. `/ops` writes a deadline row on Office → Grants. It does not submit an application.
2. **`growth` (Front Office)**
    - *Marketing:* Platform-customized social copy (Twitter/X, LinkedIn) with local market context.
    - *Sales & Support:* Incoming queries (customer WhatsApp / live chat). High intent stores `next_action` / `next_action_by` (next Lagos weekday). Every successful customer WhatsApp DM with a phone files Office → CRM. n8n upserts a Zoho Books contact only with an email or once the stage is qualified+. Do not invent calendar slots. Grant outbound is Office → Grants, not Growth.
    - *Pitch decks:* Desk **session** on the bet chats Guy Kawasaki’s 10 slides from the Card, one at a time. The markdown pack (`/site/deck/{token}`) updates every turn. 10/20/30: ten slides, no invented 11th. `/growth Pitch deck for HomeGauge` on ops Telegram continues the same job. Humans Accept on `/admin/growth`. Chat never Accepts. Do not invent waitlist/MAU/burn or a competitor grid — quote only Card fields; missing facts stay `[TO BE COMPLETED]`. The clerk cannot send. Export a PDF and `/file` it under `{bet}/product`. Legal reviews claims if you paste the pack; it does not write the plan. Customer WhatsApp stays sales, not this session.
    - *Search ads:* Desk **Ads** on the bet chats Google Search RSA from the Card (URL, geo/keyword cells, headlines ≤30, descriptions ≤90, Pexels queries). Humans Accept, then either follow **Book it yourself** in the Google Ads or Meta UI from the pack, or Place on `/admin/growth`. Do not do both for the same channel. Go `POST http://n8n:5678/webhook/ads-place`. n8n holds Google Ads OAuth and Facebook Ads OAuth (Google sunset developer tokens on 9 September 2026; API access is the Cloud project that owns the Google Ads OAuth client), reads remaining funds, and places discovery as `{slug}-discovery` (platform-minimum daily in account currency, usually NGN; remaining/30 ≈ one month, all cells) or mature as `{slug}` (remaining/30, Card winning segments only) after a human marks the Card mature. Exact match, Google Search only, one experiment per cell. `ads-prune` at 07:00 Lagos waits a full week, then pauses cells that spent with 0 clicks and turns off Lagos dayparts that wasted while another daypart got clicks (conversions wait two weeks, and only if tracking exists). Place stamps UTM to that campaign name. `ads-ga4` at 06:20 Lagos pulls paid sessions and a GA4 funnel (`runFunnelReport`) onto the Growth book, then files a **proposed** glance job (one per Lagos day, updates if the numbers changed) and a Product paid-cells job per bet that got sessions. Go drops geo/keywords not on the Card and records that on the pack (`looked`). Ops `/growth How are the ads doing in GA4?` is the same read-only note. Ids, optional daily ceiling, and company-wide funnel fallback on Defaults → Ads. Prefer the Funnel line on the bet Card (`TRAFFIC.md`). GA4 property id on Defaults → Traffic. Chat never Places and never marks mature. Campaigns start PAUSED unless Defaults say ENABLED. Never put Ads tokens on the Go worker.
    - *Social:* Extra HTTP route `/departments/social`. Drafts one organic post from the Card, named CRM cells, and ranks on `/admin/social`. Rotates content types and prefers types ranked 4 or 5. Gemini image generation uses `GEMINI_API_KEY` and `GEMINI_IMAGE_MODEL`. The 10:00 Lagos cycle (`socialCycle000001`) files a ready row. Grok Bot posts on granted accounts and files the live URL. Owner ranks the live post from 1 to 5. This clerk does not send WhatsApp or email and does not spend ads. Customer WhatsApp refuses `/social`.
    - *SEO:* Not a worker. Copy `.cursor/rules/onsite-seo.mdc` and `traffic.mdc` into the public site repo. Keep `TRAFFIC.md` at the repo root (phrases, cells, first-party form, ads landing, funnel events). Paste Funnel, Cells, and Lead onto the project SEO tab so the WhatsApp clerk and Search ads share them. Walk cite → FAQ → schema → title/meta → form from the designed page. The form opens WhatsApp with the answers (mailto info@ when the number is blank). Visible page is the source of truth. Offsite listings are ordinary Delivery tasks. Search Console / GA4 **ids** on Defaults; last-28-days snapshots from n8n. `/seo` on ops Telegram says the worker is gone. Customer WhatsApp still refuses the prefix.
3. **`crm` (Pipeline)**
    - Qualify, update, follow up, pipeline stages. Extra HTTP route on the same Go process (`/departments/crm`), not a new container. The desk book is **Office → CRM** (`/admin/crm`): a person, an offer, a stage, and a timeline of email / WhatsApp / calls. WhatsApp, info@, `/crm`, and a logged call upsert a touch. `/crm follow up Apex` proposes the next touch from that timeline and stores `next_action_by`. The 08:30 Lagos Telegram card lists due/overdue rows to owner/BDM with Delivery (`GET /internal/v1/delivery/digest`; `GET /internal/v1/crm/due` still exists) — it does not text the customer. A Fathom sales call files a CRM touch only when the calendar title names a bet and the invitee is already on the book (not staff). Important mail pings owner/BDM via `GET /internal/v1/mail/watchers`. Notification sequences and upsell plays are later and still must not auto-send. n8n writes Zoho **Books contacts** only with an email or once the stage is qualified/proposal/won (invoices). Do not add a Zoho CRM credential unless they buy Zoho CRM.
4. **`community` (Community Manager)**
    - *Welcome, weekly intro, progress, lesson help, FAQ, moderation, engagement, DM billing link.* One **mandate** per student room (desk `/admin/community`): brief + catalog + `telegram_chat_id`. Host on the **Academy Telegram** bot (Go inbound `POST /webhook/telegram-academy/webhook`) — Cloud API WhatsApp cannot join ordinary groups. Live public LMS catalog overlays every turn. Join onboard binds the `lms` chat id. Students DM the bot their LMS email for payment; never quote receipts in the group. Weekly intro still **sends** from n8n; skipped when the linked bet’s stage has no pings (parked/killed/idea). Stay silent on chatter (`speak: false`). Escalate to a human when the catalog does not cover it or when billing needs an LMS lookup. Ops prefixes on the Academy bot are refused. On customer WhatsApp, office prefixes (`/accounts`, `/ops`, `/legal`, `/seo`, `/today`) are `access_denied`. Staff use ops Telegram, identified by People `telegram_id`.
5. **`productdev` (Engineering Lab)**
    - *Product Ops / QA:* Code diffs or logs from GitHub webhooks; bugs and leaked secrets.
    - *Customer Success:* Cohort telemetry → churn risk and retention copy.
    - *Product validation:* Port of the idea-validation loop (hypotheses → intern mission → evidence → GO/PIVOT/KILL) plus **journey placement**. Playbooks live in `internal/journeys`. The worker only proposes `suggested_journey` / `suggested_gate` / `mission`. The desk commits. `/validate` also proposes Card hypothesis, mission, evidence, and paid-cell Search segments; Accept on Product writes those fields. It never marks ads mature and never Places. Chat never stamps GO / PIVOT / KILL. WhatsApp intern nag is later. Set `context_data.action` to one of `generate_hypotheses`, `generate_plan`, `generate_mission`, `generate_interview_guide`, `analyse_evidence`, `analyse_paid_cells`, `update_hypothesis`, `recommend_next_experiment`, `generate_decision_report`, `place_on_journey`.

## 5. RECOMMENDED TECH STACK SPECIFICATIONS

- **Go 1.23+**, stdlib `net/http` (chi only if routing would otherwise get messy).
- **LLM:** small `Completer` interface; remote HTTP only; swap providers via `.env`.
- **Caddy** on the host when a domain is ready (Go, native, automatic TLS).
- n8n + Docker Compose v2 + native PostgreSQL.

Host packages required: Docker Engine + Compose v2 plugin, Git, native PostgreSQL. Caddy only after DNS exists.

### n8n workflows as code

Do **not** ask the founder to click nodes. Workflows live in `n8n/workflows/*.json` (stable `id` per file) and are imported with `scripts/sync-n8n-workflows.sh`. Credentials (Telegram, WhatsApp, Zoho Books OAuth, Zoho Mail SMTP) stay in the n8n UI / Postgres — never in git.

**Channel register:** `CHANNEL_SETUP.md` is the living inventory of credential IDs, workflow IDs, prefixes, Zoho org/account ids, and the From address. Update it in the same change whenever you add or change a channel. Repo usage + tree: `README.md`. Desk Docs: player sheets then worker specimens (`agents/internal/admin/playbook/`). Player pages stay free of JSON.

- Compose mounts `./n8n/workflows` read-only at `/home/node/workflows`.
- Owner assignment: `n8n/instance.json` (`projectId` on import; `--userId` re-owns and fails on n8n 2.x).
- Re-importing the same `id` updates the workflow. Import deactivates. `./scripts/sync-n8n-workflows.sh` republishes webhooks, the community weekly cron (`commWeeklyPing01`), scholarship daily nudge (`commScholDaily01`), daily engage/airtime (`commEngageDaily01` 09:30 Lagos check-in on greeting days, skipped when the class was quiet yesterday; `commEngageAirtime1` 16:00 Lagos DMs the winner every day, retries that private note, and posts the ₦500 group note every other day; if the DM still fails, the group hears the win and is asked to have the winner open a chat), Delivery morning ping (`deliveryDaily00001`, 08:30 Lagos — CRM due rides on this card), Files place (`filesPlace0000001`), Fathom notes (`pmNotesFathom00001`), delay-apply (`delayApply0000001`), Social cycle (`socialCycle000001`, 10:00 Lagos), **and** Execute Workflow children (`booksWriteDoc0001`, `crmUpsertCont0001`, `emailOutbox000001`). Academy Telegram inbound is Go — do not republish `acadTelegram00001`. It then **restarts n8n** so Telegram/WhatsApp actually bind (CLI import leaves those hooks dark). Override with `N8N_PUBLISH=id1,id2` if needed. An inactive Books write replies on WhatsApp as `Workflow is not active and cannot be executed.` A GitHub Release runs that script on the VM after Compose rebuild (`scripts/deploy.sh`). Do not deploy on every merge to `main`.
- Manual-trigger smoke tests do not need publishing. Webhook/Telegram/WhatsApp/cron flows **must** be published so production URLs work.
    - n8n HTTP Request nodes call `http://agents:8000/departments/{internal-ops,accounts,growth,social,product-dev,community,crm,legal,delivery}` with `X-Internal-Token`. Community mandate: `GET http://agents:8000/internal/v1/community/mandate`. Ops Telegram staff: `GET http://agents:8000/internal/v1/staff?telegram_id=`. Mail watchers: `GET http://agents:8000/internal/v1/mail/watchers?project=`. Desk CRM: `GET http://agents:8000/internal/v1/crm/contacts`. CRM due (also folded into `GET /internal/v1/delivery/digest` for owner/BDM): `GET http://agents:8000/internal/v1/crm/due`. Desk defaults: `GET http://agents:8000/internal/v1/settings` (org, paid-through, expense accounts, Paystack currency, Ads ids). Delivery overlay: `GET http://agents:8000/internal/v1/delivery/context`. Third-party inventory: `TOOLS.md` (GitHub). Zoho Books writes go through n8n (`n8n/workflows/books-write.json`), never the Go worker. Ads Place goes through n8n (`n8n/workflows/ads-place.json`), never the Go worker. First body must be **static JSON** (`context_data` an object). Expressions only after a trigger exists.

---

### YOUR NEXT STEP

When asked to implement (not before), generate:

1. Root `docker-compose.yml` — n8n + Go `agents` only, memory caps, `agent-network`, host Postgres via `host.docker.internal`.
2. `agents/Dockerfile` (multi-stage, `linux/arm64` static binary) and `agents/go.mod`.
3. `agents/cmd/server/main.go` — department routes, timeouts, health endpoint.
4. Department packages + `internal/llm` provider switch, contract-compliant JSON.

Follow `SERVER_INIT_INSTRUCTIONS.md` for host Postgres, firewall, and boot order.

When people have used the desk Help? bot: the founder pastes `/admin/guide/asked.md` (or you read `/admin/guide`). Fold unanswered or weakly answered items into `agents/internal/admin/guide/faq.md`. If a playbook was wrong, fix `playbook/*.html` and `guide/handbook.md`. Form walk-throughs: add a row to the catalog in `guide_forms.go` (same POST as the page; never Accept). The LLM picks a catalog id from intent — do not add keyword matchers. Those files are what the bot embeds. Do not invent screens or stages. Stamp is an old word for Accept on the Decide tab.

Staff Accept and Turn away also write `desk_episodes` (Docs → Episodes). Download `/admin/episodes/episodes.md` and fold a repeating Turn-away reason into `faq.md` or a Go checker (GuardAds-shaped). Do not train a model on those rows. Do not copy Academy Telegram or customer WhatsApp into that table. Chat still never Accepts.
