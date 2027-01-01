# Third-party tools

Every system this office talks to. Add a section here the day you wire a new vendor — `go test ./internal/admin` fails if compose, `.env.example`, or an n8n credential shows up without a row.

Secrets stay in the VM `.env` or n8n Credentials, never git. Accounts / Books / Paystack **ids** live on desk **Defaults** (`/admin/settings`), not in this file and not in n8n JSON.

## Live

### n8n

- **Id:** `n8n`
- **URL:** https://n8n.io/
- **Role:** Orchestration: webhooks, cron, Zoho/Paystack client, execution logs. Public `/webhook*` and an allowlisted editor at `/home` (plus `/signin*`, `/rest*`, `/assets*`). Not a catch-all on the hostname.
- **Where:** Docker service n8n. Desk iframes `/home`.
- **Secrets:** `N8N_ENCRYPTION_KEY` and `N8N_LICENSE_ACTIVATION_KEY` on the VM `.env`. Per-app tokens live in n8n Credentials, not git.
- **Env:** `N8N_ENCRYPTION_KEY`, `N8N_LICENSE_ACTIVATION_KEY`, `N8N_HOST`, `N8N_PROTOCOL`, `N8N_WEBHOOK_URL`, `N8N_BLOCK_ENV_ACCESS_IN_NODE`, `N8N_BASE_URL`

### Zoho Books

- **Id:** `zoho-books`
- **URL:** https://www.zoho.com/books/
- **Role:** Ledger. Expenses, bills, invoices, contacts, customer payments, tax_id. Go never computes VAT/WHT.
- **Where:** n8n OAuth (Books write, Paystack paid, CRM upsert for invoices when there is an email or the stage is qualified+). Ops Telegram receipts: Go worker then `POST http://n8n:5678/webhook/books-write` (`X-Internal-Token`). Caddy 404s that path on the public host. The CRM story lives on the desk (`GET /internal/v1/crm/contacts`). Org ids and chart-of-accounts ids on the desk Defaults.
- **Secrets:** OAuth tokens in n8n credential Zoho Books. Never `.env`, never the Go worker.
- **n8n credentials:** `Zoho Books`
- **Desk keys:** `zoho.organization_id`, `zoho.paid_through_account_id`, `zoho.default_expense_account_id`, `zoho.account.office_supplies_id`, `zoho.account.advertising_id`, `zoho.account.lodging_id`, `zoho.account.uncategorized_id`, `zoho.deposit_to_account_id`

### Zoho Mail

- **Id:** `zoho-mail`
- **URL:** https://www.zoho.com/mail/
- **Role:** Company mailbox info@themobileprof.com. SMTP out (a pending draft a human asked for). IMAP in (CRM thread summary on Office → CRM; important mail pings owner/BDM).
- **Where:** n8n credentials. SMTP smtppro.zoho.com:465. IMAP imappro.zoho.com:993. Ops Telegram `/approve` is Go → `POST http://n8n:5678/webhook/email-outbox`. Caddy 404s that path on the public host.
- **Secrets:** App password in n8n only.
- **n8n credentials:** `Zoho Mail info@`, `Zoho Mail info@ IMAP`

### Paystack

- **Id:** `paystack`
- **URL:** https://paystack.com/
- **Role:** Collect invoice payments (Payment Request). Webhook verifies then n8n books customerpayments in Zoho.
- **Where:** n8n owns the one Paystack webhook, https://workers.themobileprof.com/webhook/paystack-paid. Zoho invoices stay here. IGetBelle charges (`product=igetbelle`, reference `igb_`) are forwarded to the IGetBelle API. Deposit account id on the desk.
- **Secrets:** `PAYSTACK_SECRET_KEY` on the VM `.env` → n8n container. Never git. Never the Go worker.
- **Env:** `PAYSTACK_SECRET_KEY`
- **Desk keys:** `paystack.currency`, `zoho.deposit_to_account_id`

### Telegram

- **Id:** `telegram`
- **URL:** https://core.telegram.org/
- **Role:** Two bots. Ops (`Telegram account`): office assistant in Go. Staff identified by People `telegram_id`. One desk per turn; prefixes are optional shortcuts. Chat never Accepts. Academy (`Telegram Academy`): student groups, live LMS catalog, join welcome to https://lms.themobileprof.com/mini-courses/scholarship, DM email for billing. After a student answers an enquiry the host stops. No books, no legal, no HR on the Academy bot.
- **Where:** Go `POST /webhook/telegram-ops/webhook` and `POST /webhook/telegram-academy/webhook` (Caddy). After Accounts work, Go calls n8n Books write. `/approve` `/kill` `/stop` call n8n Email outbox (owner/BDM). n8n Delivery morning ping at 08:30 Lagos still **sends** on the ops bot. n8n Community weekly intro still **sends** on the Academy bot. Do not republish n8n Academy Telegram inbound — it would steal the webhook.
- **Secrets:** `TELEGRAM_OPS_BOT_TOKEN`, `TELEGRAM_OPS_WEBHOOK_SECRET`, `TELEGRAM_ACADEMY_BOT_TOKEN`, `TELEGRAM_ACADEMY_WEBHOOK_SECRET` on the VM `.env` → agents. Academy token is the same as n8n credential Telegram Academy (weekly intro). Never git.
- **Env:** `TELEGRAM_OPS_BOT_TOKEN`, `TELEGRAM_OPS_WEBHOOK_SECRET`, `TELEGRAM_OPS_WEBHOOK_URL`, `TELEGRAM_ACADEMY_BOT_TOKEN`, `TELEGRAM_ACADEMY_WEBHOOK_SECRET`, `TELEGRAM_ACADEMY_WEBHOOK_URL`
- **n8n credentials:** `Telegram account`, `Telegram Academy`

### ClubKonnect

- **Id:** `clubkonnect`
- **URL:** https://www.clubkonnect.com/
- **Role:** Student airtime. Go still scores yesterday every day and can send ₦`REWARD_AMOUNT` to that day’s most engaged Academy student (room chat + lesson questions + confirmed invites) after they confirm a Nigerian number in a private chat with the Academy host. A student who collected in the last 7 days is scored at half unless they still lead. The group hears the ₦500 note only every other day. If the winner’s private DM still fails after the retries, the group hears the win and is asked to have that person open a chat.
- **Where:** Go `clubkonnect` client on the 16:00 Lagos airtime beat (`POST /internal/v1/community/daily-engage` with `beat=airtime`, n8n `commEngageAirtime1`). Not n8n. Students never hear the vendor name. The 09:30 check-in does not send airtime. Go posts that check-in only on greeting days, and it skips the post when yesterday had no student talk.
- **Secrets:** `CLUBKONNECT_USERID` and `CLUBKONNECT_APIKEY` on the VM `.env` → agents. Never git. Whitelist the VM IP on the ClubKonnect dashboard if sends fail.
- **Env:** `CLUBKONNECT_USERID`, `CLUBKONNECT_APIKEY`, `REWARD_AMOUNT`
- **Desk keys:** `community.lms_register`, `community.telegram_invite`, `community.telegram_bot`

### TheMobileProf LMS

- **Id:** `lms`
- **URL:** https://lms.themobileprof.com
- **Role:** Public course catalog plus paid lesson bodies for the Academy community worker. `GET /api/courses` and `/api/mini-courses` are open. Lesson text is `POST /api/auth/admin/login` then `GET /api/admin/courses/{id}/lessons`. Open scholarship season is `GET /api/mini-courses/scholarship` (end date, discount name — not the code). Admin JWT then `GET /api/admin/sponsorships`, `GET /api/admin/sponsorships/{id}/usage` (code-use counts only), and `GET /api/mini-courses/scholarship/capstone/ranking` (lab tests passed, awards). Quiz answers and another student's paid/unpaid status are still not wired. Public list_price is not a receipt. Billing stays in Telegram DMs; a linked email files a Community job for a human. Discount codes never go in the student group.
- **Where:** Go `lms.Client` on every community turn. Desk Community Students tab stores Telegram id + LMS email the student DMs.
- **Secrets:** `LMS_EMAIL` and `LMS_PASSWORD` on the VM `.env` → agents (LMS admin used for catalog/lesson publish). Never git. Prefer a dedicated `community-bot@` admin over a founder login when you can.
- **Env:** `LMS_API_BASE`, `LMS_EMAIL`, `LMS_PASSWORD`

### WhatsApp (Meta Cloud API)

- **Id:** `whatsapp`
- **URL:** https://developers.facebook.com/docs/whatsapp/cloud-api
- **Role:** Customer 1:1 chat and CRM. Bare DMs are Growth; every successful DM with a phone files Office → CRM. Books upsert only with an email or once the stage is qualified+. Office prefixes (`/accounts`, `/ops`, `/legal`, `/seo`, `/today`, `/file`, `/approve`) are refused — staff use ops Telegram. Cloud API numbers cannot join ordinary WhatsApp groups — student rooms are Academy Telegram.
- **Where:** n8n Customer WhatsApp. No admin-phone allowlist.
- **Secrets:** Tokens in n8n WhatsApp credentials.
- **n8n credentials:** `WhatsApp OAuth account`, `WhatsApp account`

### DeepSeek

- **Id:** `deepseek`
- **URL:** https://www.deepseek.com/
- **Role:** Default text LLM for department workers (classifier, chat) and the desk Help? guide. Text-only — no OCR. If a call errors, Go tries Gemini / OpenAI / Anthropic when those keys are set.
- **Where:** Go agents via `LLM_PROVIDER=deepseek`.
- **Secrets:** `DEEPSEEK_API_KEY` (or `LLM_API_KEY`) on the VM `.env` → agents container.
- **Env:** `LLM_PROVIDER`, `LLM_MODEL`, `LLM_API_KEY`, `LLM_BASE_URL`, `DEEPSEEK_API_KEY`, `DEEPSEEK_MODEL`, `DEEPSEEK_BASE_URL`

### Google Gemini

- **Id:** `gemini`
- **URL:** https://ai.google.dev/
- **Role:** Vision OCR for receipt/invoice photos. Default model gemini-3.6-flash. Does not invent amounts when the image is unreadable. Also a text fallback when the primary chat provider errors (desk Help? bot included). Social posts that need a still use the same key and `GEMINI_IMAGE_MODEL` (default `gemini-3.1-flash-lite-image`).
- **Where:** Go agents when `context_data` includes `image_base64`. n8n downloads Telegram/WhatsApp photos. Social cycle and the Social book call Gemini image generation when a draft sets `image_prompt`.
- **Secrets:** `GEMINI_API_KEY` on the VM `.env` → agents container.
- **Env:** `GEMINI_API_KEY`, `GEMINI_MODEL`, `GEMINI_IMAGE_MODEL`, `GEMINI_BASE_URL`

### Fathom

- **Id:** `fathom`
- **URL:** https://fathom.video/
- **Role:** Meeting notetaker. Webhook when a recording is ready → Delivery proposes a week plan. Accept on the Delivery desk writes tasks. Chat never Accepts. Customer WhatsApp is not a chase channel.
- **Where:** n8n workflow Fathom notes. Production URL `https://workers.themobileprof.com/webhook/pm-notes`. Include summary, action items, and transcript on the Fathom webhook. Calendar titles should name the bet slug.
- **Secrets:** `FATHOM_API_KEY` and `FATHOM_WEBHOOK_SECRET` on the VM `.env` → n8n container. Never git. Never the Go worker.
- **Env:** `FATHOM_API_KEY`, `FATHOM_WEBHOOK_SECRET`

## Host

### PostgreSQL

- **Id:** `postgres`
- **URL:** https://www.postgresql.org/
- **Role:** Two databases on the host: n8n (orchestration) and aiworkers (company desk).
- **Where:** Native systemd on the VM. Never a Docker container.
- **Secrets:** `POSTGRES_*` for n8n. `ADMIN_DATABASE_URL` for the desk. Not in git.
- **Env:** `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `ADMIN_DATABASE_URL`

### Caddy

- **Id:** `caddy`
- **URL:** https://caddyserver.com/
- **Role:** TLS on 443. `/` and `/site*` plus `/admin*` → agents. `/webhook/telegram-ops*` and `/webhook/telegram-academy*` → agents. `/webhook/books-write*`, `/webhook/email-outbox*`, and `/webhook/ads-place*` 404. Other `/webhook*` `/form*` → n8n. Editor allowlist `/home*` `/signin*` `/rest*` `/assets*` `/static*` `/types*` → n8n. `/n8n/` redirects to `/home`. No catch-all to n8n. `/departments` and `/internal` stay unpublished.
- **Where:** Native on the host. Site block in `Caddyfile` (repo) → `/etc/caddy/conf.d/workers.caddy`. `/etc/caddy/Caddyfile` only imports `conf.d` so `enterprisellm.ng` can share the VM.
- **Secrets:** None in git. ACME via the public hostname.

## Code-ready

### OpenAI

- **Id:** `openai`
- **URL:** https://platform.openai.com/
- **Role:** Optional text LLM. Set `LLM_PROVIDER=openai` and `OPENAI_API_KEY` (or `LLM_API_KEY`). Also tried as a fallback when the primary provider errors.
- **Where:** Go Completer.
- **Secrets:** `OPENAI_API_KEY` / `LLM_API_KEY` on the VM `.env`.
- **Env:** `OPENAI_API_KEY`, `OPENAI_MODEL`, `OPENAI_BASE_URL`

### Anthropic

- **Id:** `anthropic`
- **URL:** https://www.anthropic.com/
- **Role:** Optional text LLM. Set `LLM_PROVIDER=anthropic` and `ANTHROPIC_API_KEY`. Also tried as a fallback when the primary provider errors.
- **Where:** Go Completer.
- **Secrets:** `ANTHROPIC_API_KEY` on the VM `.env`.
- **Env:** `ANTHROPIC_API_KEY`, `ANTHROPIC_MODEL`, `ANTHROPIC_BASE_URL`

### Google Search Console

- **Id:** `google-search-console`
- **URL:** https://search.google.com/search-console
- **Role:** Your verified property only: queries, pages, clicks, impressions, position. Free API. n8n pulls ~28 days as `ga4-read`. Quote that snapshot; onsite SEO is Cursor in the bet repo.
- **Where:** n8n workflow SEO GSC pull (same `googleApi` credential as GA4, plus `webmasters.readonly`). Property URL on desk Defaults (`seo.gsc_site_url`). Snapshot on `POST /internal/v1/seo/gsc`. The Go worker never holds the JSON key.
- **Secrets:** Same n8n credential Google Analytics (add Search Console scope). Never git, never `.env`, never the Go worker.
- **n8n credentials:** `Google Analytics`
- **Desk keys:** `seo.gsc_site_url`

### Google Analytics (GA4)

- **Id:** `google-analytics`
- **URL:** https://analytics.google.com/
- **Role:** Your GA4 property. Organic last-28-days for SEO. Paid last-7-days (sessions, engagement, key events) plus a funnel report to evaluate Place. Funnel steps are events that already fire on the site — not an invented checkout.
- **Where:** n8n SEO GA4 pull and Ads GA4 pull (`googleApi` service account, not person OAuth). Property id on desk Defaults (`seo.ga4_property_id`). Funnel steps: prefer the Funnel line on the bet Card (`TRAFFIC.md` in the site repo); company-wide fallback is Defaults → Ads (`ads.funnel_steps`). Snapshots on `POST /internal/v1/seo/ga4` and `POST /internal/v1/ads/ga4`. The Go worker never holds the JSON key.
- **Secrets:** Service account JSON in n8n credential Google Analytics. Never git, never `.env`, never the Go worker.
- **n8n credentials:** `Google Analytics`
- **Desk keys:** `seo.ga4_property_id`, `ads.funnel_steps`

### PageSpeed Insights

- **Id:** `pagespeed`
- **URL:** https://developers.google.com/speed/docs/insights/v5/get-started
- **Role:** Core Web Vitals / Lighthouse for a URL you name. Free quota with an API key from Google Cloud. Numbers come from Google — the clerk must not invent them.
- **Where:** Go agents when `PAGESPEED_API_KEY` is set. Key in the VM `.env`.
- **Secrets:** `PAGESPEED_API_KEY` on the VM `.env` → agents container. Never git.
- **Env:** `PAGESPEED_API_KEY`

### Google Ads

- **Id:** `google-ads`
- **URL:** https://ads.google.com/
- **Role:** One company account. Growth drafts Search RSA (headlines ≤30, descriptions ≤90, geo + keyword test cells). After Accept, you either follow **Book it yourself** in the Google Ads UI from the pack, or click **Place** so n8n books the same campaign. Do not do both for the same channel. Discovery Place is a cheap probe on campaign `{slug}-discovery`: platform-minimum daily in the account currency (usually NGN), never more than remaining/30 (about one month), all cells. Mature Place is a separate campaign `{slug}` after you mark the Card mature with winning Search segments: remaining/30, those cells only. Exact match only, Google Search network only, one ad group per cell. Place stamps utm_campaign to that campaign name so GA4 can score the ads. Campaigns start PAUSED unless Defaults → Ads says ENABLED.
- **Where:** Go `POST http://n8n:5678/webhook/ads-place` (`X-Internal-Token`). Caddy 404s that path on the public host. n8n reads `account_budget` then `googleAds:mutate` (v26). Each morning `ads-prune` waits a full week, then pauses dead cells and turns off Lagos hours/days that spent with 0 clicks. `ads-ga4` at 06:20 Lagos pulls paid sessions and the funnel. Customer id, MCC login id, optional daily ceiling, and status on desk Defaults. Funnel: bet Card first (`TRAFFIC.md`), else `ads.funnel_steps`. Chat never Places. The Go worker never holds Ads tokens.
- **Secrets:** OAuth tokens in n8n credential Google Ads (adwords scope). Google sunset developer tokens on 9 September 2026. API access is the Google Cloud project that owns that OAuth client: enable the Google Ads API, then apply for Explorer (or higher) on the Google Ads API Overview page so production accounts work. Never git. Never the Go worker.
- **n8n credentials:** `Google Ads`
- **Desk keys:** `ads.google_customer_id`, `ads.google_login_customer_id`, `ads.daily_cap`, `ads.campaign_status`, `ads.funnel_steps`

### Facebook Ads

- **Id:** `facebook-ads`
- **URL:** https://www.facebook.com/business/ads
- **Role:** One company ad account. After Accept, you either follow **Book it yourself** in Ads Manager from the pack, or Place on Meta. Discovery Place reads remaining funds (balance or spend cap) and uses Meta’s minimum daily as the campaign budget (never more than remaining/30) on `{slug}-discovery`, with an ad set per geo/keyword cell. Mature Place uses `{slug}` and remaining/30 on the Card’s winning segments only. Each cell link gets UTM (facebook / cpc / that campaign name / cell). Nigeria geo. Campaigns start PAUSED unless Defaults → Ads says ENABLED. Do not Place and also create the same cells in Ads Manager.
- **Where:** Same Go webhook `/webhook/ads-place` with `channel=meta`. n8n Graph API campaign → ad set → creative → ad. Each morning `ads-prune` waits a full week, then pauses dead ad sets and turns off wasted hours/days per cell. Ad account id and Page id on desk Defaults. Chat never Places. The Go worker never holds Ads tokens.
- **Secrets:** OAuth tokens in n8n credential Facebook Ads (`ads_management`). Never `.env`, never the Go worker.
- **n8n credentials:** `Facebook Ads`
- **Desk keys:** `ads.meta_ad_account_id`, `ads.meta_page_id`, `ads.daily_cap`, `ads.campaign_status`

### LinkedIn organic posts

- **Id:** `linkedin-organic`
- **URL:** https://www.linkedin.com/developers/
- **Role:** Company Page posts (and, if you grant it, member posts). The Social clerk drafts; Grok Bot currently publishes on the accounts you granted. The office does not yet call the LinkedIn Posts API.
- **Where:** When posting is wired, n8n will call `POST https://api.linkedin.com/rest/posts` with `w_organization_social` for a Page. The authenticated member must be ADMINISTRATOR, CONTENT_ADMIN, or DIRECT_SPONSORED_CONTENT_POSTER on that Page. Community Management API is a vetted product: apply on the app Products tab, start on Development tier, then Standard for live volume.
- **Secrets:** OAuth client secret and member access token belong in n8n Credentials, never git, never the Go worker. Page organization id belongs on desk Defaults once that key exists.
- **Needs:** A LinkedIn Page, a developer app tied to that Page, and Community Management API approval. Do not paste tokens into chat or Defaults.

### X organic posts

- **Id:** `x-organic`
- **URL:** https://console.x.com/
- **Role:** Posts on the company X account. The Social clerk drafts; Grok Bot currently publishes on the accounts you granted. The office does not yet call the X API.
- **Where:** When posting is wired, n8n will call `POST https://api.x.com/2/tweets` with a user token that has `tweet.write`. The API is pay-per-use: buy credits in the Developer Console before any call succeeds. A post without a URL is billed at the create-post rate; a post that contains a URL is billed higher. Current rates live in the console.
- **Secrets:** API key, API secret, OAuth 2.0 client id and secret, and the user access token (plus refresh token if you use `offline.access`) belong in n8n Credentials, never git, never the Go worker.
- **Needs:** An X account that owns the developer app, a funded credit balance, and Read and write app permissions.

### Facebook Page organic posts

- **Id:** `facebook-organic`
- **URL:** https://developers.facebook.com/
- **Role:** Organic posts on the company Facebook Page. This is separate from Facebook Ads Place. The Social clerk drafts; Grok Bot currently publishes on the accounts you granted. The office does not yet call the Pages feed API.
- **Where:** When posting is wired, n8n will call `POST /{page-id}/feed` or `/{page-id}/photos` with a Page access token and `pages_manage_posts`. The Facebook Ads credential (`ads_management`) does not grant organic Page posting.
- **Secrets:** Page access token or Business system-user token in n8n Credentials, never git, never the Go worker. Page id can reuse Defaults `ads.meta_page_id` once posting is wired.
- **Needs:** A Meta Business app, Facebook Login for Business, Page admin on the posting Page, and App Review Advanced Access before anyone outside the app roles can connect. Standard Access is enough while you and other app-role people test.

### Instagram organic posts

- **Id:** `instagram-organic`
- **URL:** https://developers.facebook.com/docs/instagram-platform
- **Role:** Feed photos on a professional Instagram account. The Social clerk drafts; Grok Bot currently publishes on the accounts you granted. The office does not yet call Instagram content publishing.
- **Where:** When posting is wired, n8n will create a media container (`POST /{ig-id}/media` with a public `image_url`) and then `POST /{ig-id}/media_publish`. Instagram fetches the image from a public URL, so the still must be reachable on the internet at publish time. JPEG is the supported still format. An account can publish 100 API posts in a 24-hour window.
- **Secrets:** Page or Instagram user token with `instagram_content_publish` (Facebook Login) or `instagram_business_content_publish` (Instagram Login) in n8n Credentials, never git, never the Go worker.
- **Needs:** A professional Instagram account linked to the Facebook Page, the same Meta app as Page posting, and a public image URL. Page Publishing Authorization must be complete if Meta requires it on that Page.

### Pexels

- **Id:** `pexels`
- **URL:** https://www.pexels.com/
- **Role:** Stock stills a human searches from Growth’s suggested queries (objects and places, not generated faces). Download and `/file` under the bet’s **product** folder.
- **Where:** Browser. The clerk prints `pexels.com/search/{query}` links. No Pexels API key. No image generation.
- **Needs:** None in `.env`. A human searches and `/file`s stills.
- **Secrets:** None.

### Google Drive

- **Id:** `google-drive`
- **URL:** https://drive.google.com/
- **Role:** Company data room (Shared Drive). Ops Telegram `/file` proposes a project folder; Accept on Files; n8n uploads. The Go worker never holds OAuth tokens and never writes Drive itself.
- **Where:** n8n credential Google Drive. Shared Drive id on desk Defaults (`drive.shared_drive_id`).
- **Secrets:** OAuth tokens in n8n only. Never `.env`, never the Go worker.
- **n8n credentials:** `Google Drive`
- **Desk keys:** `drive.shared_drive_id`
