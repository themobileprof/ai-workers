# Channel setup (Telegram, WhatsApp, Email)

n8n is the public door for webhooks (`/webhook*`). The company desk is `/admin`. The public homepage is `/`. The n8n editor is `/home` (desk iframes it; `/n8n/` redirects there). Caddy allowlists editor/REST paths (`/home*`, `/signin*`, `/rest*`, `/assets*`, …) — it does not catch-all to n8n. n8n still has its own sign-in. Agents still talk over HTTP JSON. Chat apps are inbound/outbound edges. Usage and code map: [`README.md`](README.md). Field playbook on the desk: `/admin/docs`.

| Channel | Role | Identity |
| --- | --- | --- |
| Telegram | You (ops room): watch jobs, approve, poke a department | Ops bot, one private chat or group |
| Telegram | Academy student rooms (community manager) | Academy bot, student group |
| WhatsApp | Customers 1:1, field intern | One Cloud API Business number |
| Email | Formal humans: grants, investors, NDAs, invoices | One sending domain |

Do not give each department its own WhatsApp. One ops Telegram, one Academy Telegram, one customer WhatsApp, one `info@`. n8n routes to the Go workers on the **Docker network** at `http://agents:8000/departments/{internal-ops,accounts,growth,product-dev,community,crm,legal,hr}` with header `X-Internal-Token`. That hostname only works inside an n8n **HTTP Request** node (or `docker compose exec n8n ...`). It is not a browser URL.

Webhook origin is already `https://workers.themobileprof.com/` (`N8N_WEBHOOK_URL`). Production URLs look like `https://workers.themobileprof.com/webhook/<id>` — Caddy still sends **`/webhook*`** to n8n, even though `/` is now the public homepage and the editor lives at `/home`. Do **not** set `N8N_PATH` (that would prefix webhooks and break Meta/Telegram). Test URLs contain `webhook-test` and only work while Listen is on. Meta and Telegram must get the **production** URL, and the workflow must be **published/active**.

Store tokens in n8n **Credentials**, not in git. `.env` on the VM is for Postgres, encryption, LLM, license, the company desk DB, `INTERNAL_API_TOKEN`, Paystack, and Fathom (`FATHOM_API_KEY`, `FATHOM_WEBHOOK_SECRET`).

---

## Live inventory

Keep this section in sync with every channel change. IDs are not secrets. The vendor catalog GitHub shows is [`TOOLS.md`](TOOLS.md); tests parse that file.

### n8n credentials

| Name | Type | ID | Used by |
| --- | --- | --- | --- |
| Telegram account | `telegramApi` | `GD7WqGif3v6QlSbc` | Ops Telegram |
| Telegram Academy | `telegramApi` | `acadTelegrCred001` | Community weekly intro Telegram send. Inbound is Go (`TELEGRAM_ACADEMY_BOT_TOKEN`). Create in n8n; bind weekly intro if import id differs. |
| WhatsApp OAuth account | `whatsAppTriggerApi` | `Oaps5dWBa76PVrD9` | Customer WhatsApp trigger |
| WhatsApp account | `whatsAppApi` | `TpVfkoyKY6eZDl87` | Customer WhatsApp send |
| Zoho Books | `oAuth2Api` | `ByEtw1MmiDqYxQWI` | Smoke: Zoho Books; `/accounts` `/ops` expenses; CRM contact upsert |
| Zoho Mail info@ | `smtp` | `cvlEAE8BvvQ87wew` | Smoke: send email; Email outbox approved sends |
| Zoho Mail info@ IMAP | `imap` | `w6VyL4iDdwX5XgIM` | Inbound info@ |
| Google Drive | `googleDriveOAuth2Api` | `googleDriveCred001` | Files place (Shared Drive upload). Create in n8n; bind the nodes if import id differs. Paste the Shared Drive id on Defaults. |
| Google Analytics | `googleApi` | `googleAnalyticsSA001` | SEO GA4 + GSC + Ads GA4 (paid sessions and funnel). Create **Google Service Account API** (not Google Analytics OAuth2). Enable “use in HTTP Request node”; scopes `https://www.googleapis.com/auth/analytics.readonly` and `https://www.googleapis.com/auth/webmasters.readonly` (space-separated). Email `ga4-read@themobileprof.iam.gserviceaccount.com`. Bind if import id differs. GA4 property id on Defaults → Traffic. Add that email as Viewer on the GA4 property **and** as a user on the Search Console property. Link Google Ads to the same GA4 property for auto-tagging. |

SMTP host in the credential (not in git as a secret): `smtppro.zoho.com:465` SSL, user `info@themobileprof.com`. App password stays in n8n only.

### Workflows in repo

| File | n8n id | Active | What it does |
| --- | --- | --- | --- |
| `n8n/workflows/smoke-growth.json` | `smkGrwthHttp0001` | no | Manual POST growth worker |
| `n8n/workflows/smoke-social.json` | `smkSocialHttp0001` | no | Manual POST social worker |
| `n8n/workflows/smoke-community.json` | `smkCommHttp0001` | no | Manual POST community worker |
| `n8n/workflows/smoke-legal.json` | `smkLegalHttp0001` | no | Manual POST legal worker (review flags; must not send) |
| `n8n/workflows/smoke-hr.json` | `smkHrHttp0000001` | no | Manual POST HR worker (draft JD; must not hire or send) |
| `n8n/workflows/smoke-zoho-books.json` | `smkZohoBooks0001` | no | GET Zoho orgs, chart of accounts, taxes, unpaid invoices |
| `n8n/workflows/smoke-email.json` | `smkEmailSmtp0001` | no | Send one text mail From/To `info@themobileprof.com` |
| `n8n/workflows/smoke-crm.json` | `smkCrmBooks00001` | no | GET Zoho Books contacts (read-only) |
| `n8n/workflows/smoke-accounts.json` | `smkAccountsHttp01` | no | Manual POST accounts worker (hypothetical → preview, must not post) |
| `n8n/workflows/smoke-books-lookup.json` | `smkBooksWrite0001` | no | Execute Books write with `lookup` (live P&L / unpaid) |
| `n8n/workflows/smoke-paystack.json` | `smkPaystackHttp01` | no | GET Paystack `/balance` (needs `PAYSTACK_SECRET_KEY`; does not charge) |
| `n8n/workflows/crm-upsert.json` | `crmUpsertCont0001` | yes (sub-workflow) | Upsert a Books customer from `record_lead`. Must be published — Execute Workflow cannot call an inactive child. |
| `n8n/workflows/books-write.json` | `booksWriteDoc0001` | yes (sub-workflow + Go webhook) | Zoho Books client: tax_id, expense, bill, invoice + Paystack request, lookup. WhatsApp Execute Workflow and Go `POST http://n8n:5678/webhook/books-write`. Not public (Caddy 404). Must be published. |
| `n8n/workflows/paystack-paid.json` | `paystackPaid000001` | yes | Paystack webhook → Zoho `customerpayments`, and IGetBelle `igb_` charges forwarded to the API |
| `n8n/workflows/pm-notes.json` | `pmNotesFathom00001` | yes | Fathom webhook → HMAC → Delivery proposed plan (Accept on desk). Known CRM invitee + bet in title → call event, no send |
| `n8n/workflows/smoke-delivery.json` | `smkDlvrHttp00001` | no | Manual POST delivery worker (meeting notes; must not write tasks) |
| `n8n/workflows/smoke-files.json` | `smkFilesHttp00001` | no | Manual POST files worker (classify; must not write Drive) |
| `n8n/workflows/ops-telegram.json` | `opsTelegram00001` | no | Retired. Office inbound is Go `POST /webhook/telegram-ops/webhook`. Do not republish — n8n would steal the Telegram webhook. |
| `n8n/workflows/files-place.json` | `filesPlace0000001` | yes | Every 2 minutes: accepted Files rows → Telegram download → Google Drive `{slug}/{folder}/` |
| `n8n/workflows/academy-telegram.json` | `acadTelegram00001` | no | Retired inbound. Academy student rooms are Go `POST /webhook/telegram-academy/webhook`. Weekly intro still sends from `commWeeklyPing01`. Do not republish — n8n would steal the Telegram webhook. |
| `n8n/workflows/customer-whatsapp.json` | `custWhatsApp0001` | yes | Customer WhatsApp 1:1. Growth/CRM. The front desk answers every public product from the Cards. Every DM with a phone files Office → CRM. Books upsert only with an email or once stage is qualified/proposal/won. Office prefixes refused. No admin-phone allowlist. |
| `n8n/workflows/community-weekly.json` | `commWeeklyPing01` | yes | Monday 09:00 Lagos: intro in each mandated Telegram room whose bet stamp allows pings |
| `n8n/workflows/community-scholarship-daily.json` | `commScholDaily01` | yes | 09:15 Lagos daily: scholarship deadline nudge when a season ends within 21 days. Silent otherwise. Never posts a discount code. |
| `n8n/workflows/community-engage-daily.json` | `commEngageDaily01` | yes | 09:30 Lagos on greeting days: check-in only when a student talked, asked a lesson question, or confirmed an invite yesterday. Quiet class or an airtime day: Go skips the post. LLM rewords. |
| `n8n/workflows/community-engage-airtime.json` | `commEngageAirtime1` | yes | 16:00 Lagos: DM yesterday’s winner every day, with retries. On airtime days the group also gets ₦500 + yesterday’s winner (or still-on-offer). Greeting days skip that group note unless the private DM still failed; then the group hears the win and is asked to have the winner open a chat. LLM rewords; Go keeps facts. Go sends ClubKonnect. |
| `n8n/workflows/delivery-daily.json` | `deliveryDaily00001` | yes | 08:30 Lagos: Telegram today’s tasks, coming dates, and (owner/BDM) CRM due. People with a Telegram id. Empty card: no ping. |
| `n8n/workflows/crm-due.json` | `crmDueDaily00001` | no | Retired. Due rows ride the 08:30 Delivery ping. `GET /internal/v1/crm/due` still works. Do not republish. |
| `n8n/workflows/email-outbox.json` | `emailOutbox000001` | yes (sub-workflow + Go webhook) | Stores one pending draft; delay-to-send (15 min office hours / 60 after hours); Go `/approve` sends now; `/stop` `/kill` drop. `POST http://n8n:5678/webhook/email-outbox`. Not public (Caddy 404). Must be published. |
| `n8n/workflows/ads-place.json` | `adsPlace00000001` | yes (Go webhook) | Place after Accept on Growth. Discovery: campaign `{slug}-discovery`, platform-minimum daily from remaining funds in the account currency (usually NGN; never remaining/30+), all cells. Mature: campaign `{slug}`, remaining/30, winning Search segments only, after a human marks the Card mature. Google Search RSA exact-only (no partner network) or Meta campaign budget + ad set per cell. Serves all Lagos hours for a week so weekday/weekend and dayparts can learn. `POST http://n8n:5678/webhook/ads-place`. Not public (Caddy 404). Must be published. Tokens in n8n; ids on Defaults → Ads. |
| `n8n/workflows/ads-prune.json` | `adsPrune00000001` | yes | 07:00 Lagos: last-7-days hour/day metrics. Waits a full week. Pauses cells that spent with 0 clicks; turns off wasted Lagos dayparts; conversions wait two weeks and need tracking. Writes the cut onto the pack. Must be published. |
| `n8n/workflows/ads-ga4.json` | `adsGa4Daily00001` | yes | 06:20 Lagos: GA4 Data API paid sessions + `runFunnelReport` as `ga4-read` → `POST /internal/v1/ads/ga4`. Needs Defaults property id. Funnel steps: daily pull still uses Defaults → Ads; query also lists per-bet Card funnels (`TRAFFIC.md`). After save, Go files a proposed Growth glance if there were paid sessions (one job per Lagos day). Must be published. |
| `n8n/workflows/inbound-email.json` | `inbdEmailImap0001` | yes | IMAP INBOX → CRM thread summary on Office → CRM (Books contact if there is an email). No draft, no send. Important mail pings owner/BDM and the matching cofounder. CVs and noise are dropped. |
| `n8n/workflows/delay-apply.json` | `delayApply0000001` | yes | Every 2 minutes: apply Delivery plans whose delay has elapsed |
| `n8n/workflows/seo-ga4.json` | `seoGa4Daily00001` | yes | 06:00 Lagos: Analytics Data API as `ga4-read` → `POST /internal/v1/seo/ga4`. Needs Defaults property id and n8n credential Google Analytics. |
| `n8n/workflows/seo-gsc.json` | `seoGscDaily00001` | yes | 06:10 Lagos: Search Console searchAnalytics as `ga4-read` → `POST /internal/v1/seo/gsc`. Needs Defaults `sc-domain:…`, Search Console API, and `webmasters.readonly` on the same n8n credential. |
| `n8n/workflows/social-cycle.json` | `socialCycle000001` | yes | 10:00 Lagos: `POST /internal/v1/social/cycle` drafts the next organic post onto Office → Social. Grok Bot posts it and files the live URL. Must be published. |

UI leftover (not in git): `thnYcpkfxCvFveX8` “My workflow”.

### Chat prefixes (Telegram + WhatsApp)

| Message starts with | Department |
| --- | --- |
| `/community` or `/cm` | community |
| `/growth` | growth |
| `/social` | social |
| `/crm` | crm |
| `/accounts` | accounts |
| `/ops` | internal-ops |
| `/legal` | legal |
| `/seo` | gone — Cursor in the bet repo |
| `/file` | files (ops Telegram only; catalog match files itself; unsure Accept on Files) |
| `/today` `/pm` `/idea` | delivery |
| `/validate` | product-dev |
| none, 1:1 ops Telegram | office assistant picks one desk and does the work. Academy Telegram 1:1 stays community. |
| none, 1:1 WhatsApp | growth (customers; CRM upsert) |
| none, group | community |

On the **Academy** bot, `/accounts` `/ops` `/legal` `/seo` `/file` `/hr` `/approve` `/kill` `/growth` `/social` `/crm` `/validate` `/today` `/idea` are refused. Those stay on the ops bot.

Unprefixed **Academy Telegram** group chat is community. Cloud API WhatsApp cannot join ordinary groups — do not try to add that number to the LMS WhatsApp room. Write the brief and catalog on **`/admin/community`**, add the Academy bot to the student Telegram group (BotFather: `/setprivacy` **Disable** so it hears unprefixed chat; `/setjoingroups` Enable). Join binds the `lms` mandate chat id if it was empty. Chatter (`speak: false`) is not sent. Monday 09:00 Lagos the worker introduces itself in each matched Telegram room (n8n send). Do not add the **ops** bot to student groups.

Ops Telegram is gated by People `telegram_id` (Go looks up the People card). Unknown ids get the number to paste on People. Prefixes follow that card’s seat and desk ticks. **No prefix (text):** the office conductor keeps a sticky bet, picks **one** desk, and when the ask spans desks lists the order and runs only the first. Desk-only stamps (Accept, Place, mark mature, Decide, People, Defaults) get a `workers.themobileprof.com` deep link. True gaps file a guide note instead of inventing a worker. A reply to the 08:30 “Today on the desk” card is Delivery. Chat never Accepts. `/approve` `/kill` `/stop` (owner/BDM) call n8n Email outbox for a pending info@ draft. Receipt photos and `/accounts` `/ops` that classify as accounts then call n8n Books write.

Customer WhatsApp is not allowlisted. Anyone can DM. Office prefixes (`/accounts`, `/ops`, `/legal`, `/seo`, `/today`, `/file`, `/approve`) reroute to **community** (`access_denied`) and never reach Books, Legal, or Delivery. Bare DMs are Growth, which answers questions about every public product from the Cards. Every successful customer DM that has a phone files Office → CRM. n8n upserts a Zoho Books contact only when there is an email, or once the stage is qualified, proposal, or won.

Receipt photos: Telegram 1:1 snaps (and `/accounts` `/ops` for staff who may Accounts) are downloaded and OCR’d with Gemini. WhatsApp photos stay growth — not receipts. A failed read must not invent amounts.

### Company desk (admin UI)

Source of truth for **projects**, people (including Telegram ids), and Zoho default ids: **`https://workers.themobileprof.com/admin/`** (Caddy `/admin*` → agents on `127.0.0.1:8000`). Sign in with phone `2348033954301` (or the email on that user) and `ADMIN_BOOTSTRAP_PASSWORD` from the VM `.env`. This is not n8n.

- Postgres database/role **`aiworkers`** (never the n8n database). Bootstrap: `scripts/bootstrap-admin-db.sh` on the VM.
- **People** (`/admin/users`, owner only): add a person, office seat (owner / bdm / cofounder / assistant / viewer), **hours/week** (Delivery pace, default 6), and **one or more handler desks**. Assigned desks appear when **that person signs in** (`/admin/desks/{slug}` — Ask worker, chat, Accept / Turn away). Chat does not stamp. They are not on the company Board. Ticking a desk grants `web_admin`. Owner and BDM still land on Board; tick desks on their own People card if they also handle a worker. Specialized books stay at `/admin/legal`, `/admin/growth`, `/admin/delivery`, `/admin/projects` and still require that desk assignment. Onsite SEO is Cursor in the bet repo (`/admin/docs/seo`). Seat a person on a project Face tab to onboard them onto Delivery — that is roster, not hiring.
- **Projects** (`/admin/projects`) is the incubation book: name, one-liner, public URL, journey/gate (playbook stamp), stage, this-week note, and seats (`cofounder`, `assistant`). Seeded bets: MomLaunchpad, Academy, Finchest, HomeGauge, Mechazone. **Ask placement** writes a proposal only; Accept / Amend / Reject on the desk moves the stamp. The worker cannot commit. **Ask draft** (Legal) writes a proposed NDA/contract on that project; Accept on Legal or the project card. The worker cannot stamp approved or send. **Delivery** (`/admin/delivery`) holds tasks across bets. Stamp caps how many are open; hours/week on People is pace. Accept on the Delivery desk writes a proposed plan. Own `/today` check-ins may apply immediately. n8n: `GET /internal/v1/projects`, `GET /internal/v1/journeys`, `POST /internal/v1/projects/{id}/proposal`, `GET|POST /internal/v1/legal-drafts`, `GET /internal/v1/delivery/context`, `GET /internal/v1/delivery/digest`, `POST /internal/v1/delivery/checkin`, `POST /internal/v1/jobs` (`X-Internal-Token`). Proposal, legal, and job POSTs do not commit the stamp. Hypotheses are not stored yet.
- People seats: `owner`, `bdm` (all projects), `cofounder`, `assistant` (seat on a project), leftover `accounts` / `operator` / `viewer`. Handler desks (Accounts, Growth, Community, CRM, Legal, Delivery, Ops, Product) are assigned separately, one or more per person. Paste the ops-bot Telegram id on the card — that is how the office bot knows them. Capabilities: `web_admin` (desk login), `zoho_write` (reserved). `whatsapp_accounts` is leftover and unused. Onboarding is People + hours/week + Telegram id + Face seat. There is no recruiting desk.
- n8n Ops Telegram **Fetch staff** `GET http://agents:8000/internal/v1/staff?telegram_id=` with `X-Internal-Token`. Unknown ids cannot run prefixes or `/approve`.
- **Community** (`/admin/community`, community desk): one **mandate** per student room (brief + catalog + `telegram_chat_id`). If two active mandates share a bet (`lms` and `academy-lms` both map to Academy), scheduled Telegram posts send once to the Community supergroup. The old Academy group id was upgraded; Telegram delivers that id into Community, so posting both ids used to duplicate the copy in that one room. Academy inbound is Go. Live public catalog (`LMS_API_BASE`) overlays every turn; paid lesson bodies need `LMS_EMAIL` / `LMS_PASSWORD` (admin login). Adding the Academy bot to the group binds the `lms` mandate chat id if it was empty. A join welcome greets them and asks them to start https://lms.themobileprof.com/mini-courses/scholarship. After a student answers an enquiry, the host does not stack follow-up questions. Students tab stores Telegram id + LMS email they DM. `/invite` is `https://lms.themobileprof.com/join/{code}` (LMS register + Telegram host; workers `/join` redirects there). Daily class posts take turns. **Community daily airtime** (`commEngageAirtime1`) 16:00 Lagos scores yesterday (room + lesson questions + confirmed invites) and DMs the winner every day. On airtime days it also posts ₦500 even when nobody qualified, plus how to earn it, and names yesterday’s winner when there is one. If the private DM still fails after the retries, the group hears the win and is asked to have the winner open a chat, even on a greeting day. **Community daily engage** (`commEngageDaily01`) 09:30 Lagos is the check-in on greeting days only, and Go skips it when yesterday had no student talk so the bot is not the only voice in a quiet class. If the owner speaks in the group, the host stays quiet unless the owner calls the bot. The host LLM rewords; Go will not send copy that drops the amount, /invite, or the winner’s name. It retries the private DM to the winner; a student who collected in the last 7 days is less likely to win again unless they clearly lead. ClubKonnect keys stay on the VM `.env`. Another student's paid/unpaid status is still a Community job. Weekly intro: **Community weekly intro** (`commWeeklyPing01`) Monday 09:00 Lagos still **sends** from n8n. Scholarship deadline: **Community scholarship daily** (`commScholDaily01`) 09:15 Lagos when a season ends within 21 days. The worker stays silent on chatter (`speak: false`). Never quote receipts or a discount code in the group. The Cloud API WhatsApp number cannot join ordinary groups.
- n8n Customer WhatsApp does **not** fetch an allowlist. Every 1:1 DM is a customer.
- n8n **Books write**, **CRM upsert** (and their smokes), and Ops Telegram `/crm` **Fetch desk settings** `GET http://agents:8000/internal/v1/settings`. Org id, paid-through, default expense, chart-of-accounts ids (Office Supplies / Advertising / Lodging / Uncategorized), Paystack deposit account, timezone, and Paystack currency live on **Desk → Defaults**. Amend there — do not hardcode ids in the workflow. If the fetch fails, Books write still has the seeded fallbacks.
- **Third-party tools** live in [`TOOLS.md`](TOOLS.md) (GitHub). Add a section there when a vendor is wired — not a desk page.
- **n8n** in the desk (`/admin/workflows`) iframes `https://workers.themobileprof.com/home` (n8n’s overview). `/n8n/` redirects there. n8n still has its own login. Caddy allows `frame-ancestors 'self'` only so other sites cannot embed it. Public `/` is the project page. **`/webhook/telegram-ops*`** and **`/webhook/telegram-academy*`** are Go. **`/webhook/books-write*`**, **`/webhook/email-outbox*`**, and **`/webhook/ads-place*`** 404 publicly. Other **`/webhook*`** stay on n8n. Do **not** set `N8N_PATH`.
- **Docs** (`/admin/docs`) is the field playbook: **Company desk** and **Projects** first (humans), then each worker specimen. Partial workers keep a later-box until the workflow is wired. GitHub usage + code map: [`README.md`](README.md).
- Caddy must not proxy `/departments` or `/internal`. Departments stay on the Docker network.

### WhatsApp is customers

The Cloud API number is the customer line. Do not allowlist staff phones on it. Anyone can DM. To add a bookkeeper: People → Telegram id from ops bot `/start` → tick Accounts. Receipts go on Telegram, not WhatsApp. `n8n/allowlists/whatsapp-accounts.json` is leftover documentation only. `GET /internal/v1/whatsapp-accounts` is leftover and is not used to gate Customer WhatsApp.

### Zoho Books (not Mail)

- API: `https://www.zohoapis.com` (US DC). Org **TheMobileProf Technologies**, `organization_id` `939049468`, currency NGN.
- Write path: `/accounts` or `/ops` (or an unprefixed receipt photo) → worker `structured_data.zoho_action` → Go `POST http://n8n:5678/webhook/books-write` (same **Books write** workflow WhatsApp still Execute-Workflows). Zoho tokens stay in n8n.
  - `expense` — already paid: `POST /expenses` with `tax_id` from `GET /settings/taxes` (Zoho computes VAT).
  - `bill` — we owe a vendor: upsert vendor contact + `POST /bills` (unpaid). WHT is **not** a second expense; withhold on the vendor payment in Books.
  - `invoice` — we bill a customer: search Books by **name** (a short name is enough). Unique match uses that contact and the **email already on it** for Paystack. Several matches → ask for the full name, post nothing. No match → create the contact; Paystack only if this message included an email. Never invent an address. Then `POST /invoices`, mark **sent**, Payment Request kobo = **Books `invoice.total` × 100**.
  - `lookup` — `GET` unpaid invoices/bills, recent expenses, cash P&L (`/reports/profitandloss?cash_based=true`).
  - `preview` — hypothetical: apply the tax **percentage stored in Books**, post nothing.
- Do not compute VAT/WHT in the Go worker. If a Zoho call 401s, reconnect the **Zoho Books** credential with scopes: `ZohoBooks.settings.READ`, `ZohoBooks.expenses.CREATE`, `ZohoBooks.expenses.READ`, `ZohoBooks.bills.CREATE`, `ZohoBooks.bills.READ`, `ZohoBooks.invoices.CREATE`, `ZohoBooks.invoices.READ`, `ZohoBooks.invoices.UPDATE`, `ZohoBooks.contacts.CREATE`, `ZohoBooks.contacts.READ`, `ZohoBooks.customerpayments.CREATE`, `ZohoBooks.customerpayments.READ`, `ZohoBooks.reports.READ`.
- Ops Telegram reply is the audit trail (Books totals + document id + Paystack URL). Customer WhatsApp never writes Books.
- CRM path: every successful customer WhatsApp DM with a phone, plus `/crm` or inbound info@ → file **Office → CRM** (`/admin/crm`) as a touch on that person’s timeline. Upsert a **Books contact** only with an email or once the stage is qualified/proposal/won (`POST`/`PUT /books/v3/contacts`). Log a call on the person. `/crm follow up Apex` proposes the next touch from the timeline. High-intent WhatsApp stores `next_action_by` (next Lagos weekday). 08:30 Lagos Telegram lists due/overdue rows to owner/BDM on the Delivery morning card (`GET /internal/v1/delivery/digest`; `GET /internal/v1/crm/due` still exists) and does not message the customer. The desk book is conversion. Books is for invoices. Important inbound pings watchers. Do **not** add a Zoho CRM OAuth app unless they buy Zoho CRM.
- Defaults live on the desk (`/admin/settings`): `zoho.organization_id`, `zoho.paid_through_account_id`, `zoho.default_expense_account_id`, `zoho.account.office_supplies_id` / `advertising_id` / `lodging_id` / `uncategorized_id`, optional `zoho.deposit_to_account_id` (a **Bank** account for Paystack customerpayments, not Petty Cash). Seeded org `939049468`, Petty Cash `…361`, Other Expenses `…460`, Office Supplies `…400`, Advertising `…403`, Lodging `…32023`, Uncategorized `…35005`.
- Do not put Zoho tokens in `.env` or the Go worker.

### Paystack (not Flutterwave)

Paystack is the collector because Payment Requests are real AR objects (customer, line items, `offline_reference`, `charge.success` / `paymentrequest.success`) and NGN/NIBSS rails are first-class. Flutterwave is stronger for multi-country checkout, weaker for invoice reconciliation against Books. Do not run both.

- Secret key lives in the VM `.env` as `PAYSTACK_SECRET_KEY` (n8n container only). Start with `sk_test_`. Never git. Never the Go worker.
- Dashboard webhook (production, not test Listen): `https://workers.themobileprof.com/webhook/paystack-paid`. Caddy already sends `/webhook*` to n8n. Publish **Paystack paid** (`paystackPaid000001`). Paystack allows one webhook on this account. Do not point it at IGetBelle.
- n8n does **not** trust the webhook body. It re-queries `GET /transaction/verify/:reference` or `GET /paymentrequest/verify/:code`, then `POST /books/v3/customerpayments` against the Zoho invoice in Paystack metadata (`zoho_invoice_id`). Amount applied is `min(verified NGN, invoice.balance)`.
- IGetBelle Premium uses the same secret. Those charges are tagged `metadata.product = igetbelle` and `reference` starts with `igb_`. **Paystack paid** skips Zoho for them and POSTs the charge to `https://api.momlaunchpad.com/api/webhooks/paystack` (override with `IGETBELLE_PAYSTACK_WEBHOOK`) with header `X-Igetbelle-Forward` set to `PAYSTACK_SECRET_KEY`. IGetBelle accepts that header or a real Paystack signature, then verifies the reference with Paystack before turning Premium on. When IGetBelle has its own Paystack account, move the secret and point that account's webhook at the API. Leave this webhook on Zoho.
- Optional desk setting `zoho.deposit_to_account_id` (a **Bank** account in Books, not Petty Cash). If unset, Zoho uses its default deposit account. Amend on **Desk → Defaults**.
- Specimen: `/accounts Invoice Apex 250000 NGN for a 30-day pilot` (email optional if Apex is already in Books).
- Smoke: **Smoke: Paystack** is a balance GET. It must not create a charge.

### Fathom (meeting notes)

Fathom is the cheap notetaker. n8n is the door. Delivery proposes; you Accept. Customer WhatsApp is not a chase channel. Ops Telegram `/pm` remains the manual hatch.

- API key and webhook secret live in the VM `.env` as `FATHOM_API_KEY` and `FATHOM_WEBHOOK_SECRET` (n8n container only). Never git. Never the Go worker. Recreate the n8n container after adding them so `$env` sees the keys.
- Dashboard webhook (production, not test Listen): `https://workers.themobileprof.com/webhook/pm-notes`. Include **summary**, **action items**, and **transcript**. Trigger on your recordings. Caddy already sends `/webhook*` to n8n. Publish **Fathom notes** (`pmNotesFathom00001`).
- n8n verifies `webhook-id` / `webhook-timestamp` / `webhook-signature` (HMAC). If the payload is missing a transcript, it GETs Fathom with the API key. Then `POST /departments/delivery` with `channel: notes` and `invitees`. Go files a **proposed** job when `save_plan` is true. Accept on Delivery writes the rows. If the title names a bet and an invitee is already on Office → CRM (and not on People), Go also files a call event on that person. It does not create a contact. It does not send.
- Put the bet slug in the calendar title so the plan pins that card. Disclose the notetaker on the call.
- Smoke: **Smoke: delivery HTTP** posts a notes plan. It must not write tasks until you Accept.

### Email (Zoho Mail)

- Company address: **`info@themobileprof.com`**. From display name: `TheMobileProf`.
- Outbound: n8n **Send Email** + credential `Zoho Mail info@`. Paid Zoho Mail SMTP is `smtppro.zoho.com` / `465` SSL (fallback `smtp.zoho.com` if a send fails).
- Inbound: **Inbound info@** IMAP (`imappro.zoho.com:993`, credential `Zoho Mail info@ IMAP`) → CRM files a rolling story on Office → CRM (`GET /internal/v1/crm/contacts` for the prior desk story; Books notes if that is all n8n has). Nothing is drafted or sent. Newsletters, no-reply, and CVs are dropped. If CRM marks the mail **important**, n8n `GET /internal/v1/mail/watchers` and Telegram-pings owner and BDM, plus a cofounder only when `project_slug` matches their Face seat. `/crm` still looks those notes up. `/approve` `/stop` `/kill` remain for a pending draft a human asked for — inbound no longer stores one.
- Skips mail From `info@themobileprof.com` (loop) and subjects matching `n8n smoke`.
- Message the ops bot once (`/help`) after deploy so outbox learns `ops_chat_id`; otherwise the draft is still stored and `/approve` still works, but you will not get the Telegram card.
- Replies are a new message with `Re:` subject (n8n SMTP does not set `In-Reply-To`).
- Do not add a second public From (`workers@`, `hello@`); one address is the company.

---

## 0. Shared pieces (do once)

### Prove the worker with static JSON

The repo already ships `n8n/workflows/smoke-growth.json`. Import it with `scripts/sync-n8n-workflows.sh`, then in the UI open **Smoke: growth HTTP** and Execute. Do not use `{{ }}` expressions on a manual trigger — Execute workflow has no input, and empty expressions produce invalid JSON (`"context_data": }`).

If you rebuild the node by hand instead:

- Method: `POST`
- URL: `http://agents:8000/departments/growth`
- Header: `X-Internal-Token` = `={{ $env.INTERNAL_API_TOKEN }}` (or the value from the VM `.env`)
- Send Body: on
- Body Content Type: JSON
- Specify Body: Using JSON
- JSON (paste exactly):

```json
{
  "task_description": "Write a short LinkedIn post about a WhatsApp bookkeeping assistant for Lagos mechanics.",
  "context_data": {}
}
```

- Options → Timeout: at least `120000` ms (2 minutes)

Execute step. You should see `status`, `output_text`, and `structured_data`. Swap the path for `/departments/internal-ops` or `/departments/product-dev` as needed.

### After a Trigger exists (Telegram / WhatsApp / Webhook)

Then map fields. `context_data` must stay a JSON **object**, never a blank expression.

Use **Specify Body: Using JSON**:

```json
{
  "task_description": "{{ $json.message.text }}",
  "context_data": {
    "channel": "telegram",
    "chat_id": "{{ $json.message.chat.id }}"
  }
}
```

Telegram’s payload shape is `message.text` and `message.chat.id`. WhatsApp nodes differ — inspect the trigger output Schema tab and adjust. If you need to pass an object from a previous node, stringify it so the body stays valid JSON:

```json
{
  "task_description": "{{ $json.task_description }}",
  "context_data": {{ JSON.stringify($json.context_data || {}) }}
}
```

Never write `"context_data": {{ $json.context_data }}` unless you have already confirmed that field is a non-empty object.

Create a second small workflow later: **Notify ops** — Telegram send of `output_text` (truncated) + `status`. Every customer-facing flow should call it at the end so you see what went out.

---

## 1. Telegram first (about 20 minutes)

Two bots. Do not add the ops bot to student groups.

### Ops bot

Fastest loop. Proves inbound → worker → outbound on HTTPS.

1. In Telegram, talk to [@BotFather](https://t.me/BotFather) → `/newbot` → copy the token (ops).
2. Message the bot once (so a `chat_id` exists), or create a private group, add the bot, send a message.
3. n8n → **Credentials** → Telegram API → name **Telegram account** → paste token. The repo workflow **Ops Telegram** (`n8n/workflows/ops-telegram.json`) is imported and published from there — do not rebuild the nodes by hand.
4. Message the bot `/start`. It replies with your Telegram id. Paste that on People. Then `/help` lists the prefixes on that card. Owner/BDM get `/approve`. Groups are refused (1:1 only). Student rooms must use the Academy bot, not this one.
5. Confirm Telegram registered the production hook:

```text
https://api.telegram.org/bot<TOKEN>/getWebhookInfo
```

`url` must contain `/webhook/` not `/webhook-test/`. `last_error_message` must be empty.

`/approve` sends the pending **info@** draft now. `/kill` or `/stop` drops it and stops a delayed Delivery plan. Validation GO/PIVOT/KILL can reuse the same commands later.

### Academy bot (student rooms)

Cloud API WhatsApp cannot join ordinary groups. Host the LMS class here.

1. BotFather `/newbot` (a second bot). Suggested name: Academy host. Copy the token.
2. `/setjoingroups` → Enable. `/setprivacy` → **Disable** (otherwise the bot only hears slash commands and stays mute on “I am on Linux Mini lesson 3”).
3. Paste the token on the VM `.env` as `TELEGRAM_ACADEMY_BOT_TOKEN`. n8n → **Credentials** → Telegram API → name exactly **Telegram Academy** (weekly intro send). Same token.
4. Create or open the student Telegram group. Add the Academy bot. Join binds the `lms` mandate chat id if it was empty. Welcome is automatic.
5. Message `/help` in the group. Then a course/lesson line with no prefix. Chatter should stay silent. Payment: DM the bot the LMS email — never in the group.
6. `getWebhookInfo` on this bot’s token must show `https://workers.themobileprof.com/webhook/telegram-academy/webhook`.

Do not reuse the ops token on this credential.

---

## 2. Email (`info@themobileprof.com`)

Stay on **Zoho Mail** (paid year). n8n uses SMTP, not the Zoho Mail API. Books OAuth is a different credential.

### Outbound (live)

Credential **Zoho Mail info@** (`cvlEAE8BvvQ87wew`):

1. Mailbox `info@themobileprof.com` exists in Zoho Mail Admin.
2. App password from [Zoho Accounts](https://accounts.zoho.com/) → Security → App passwords (no spaces). Not the web login password.
3. SMTP: `smtppro.zoho.com`, port `465`, SSL/TLS on, user `info@themobileprof.com`. Leave Client Host Name empty.
4. IMAP must be enabled on the mailbox before inbound (Settings → Mail Accounts → IMAP). Server later: `imappro.zoho.com:993`.

**Smoke: send email** (`n8n/workflows/smoke-email.json`): open it in the UI and Execute. It sends a plain-text message From/To `info@themobileprof.com`. Check that inbox (and spam). It is inactive on purpose — do not publish.

Approved customer replies use the same SMTP node inside **Email outbox**. Departments must not each open SMTP.

### Inbound (live)

1. Enable IMAP on the mailbox (Zoho Mail → Settings → Mail Accounts → IMAP).
2. Credential **Zoho Mail info@ IMAP** (`w6VyL4iDdwX5XgIM`): `imappro.zoho.com`, `993`, SSL, user `info@themobileprof.com`, same app password as SMTP.
3. **Inbound info@** is published. Send a mail **to** `info@` from a non-`info@` address (your Gmail). Customer mail: a story lands on Office → CRM; nothing is sent. If it looks important, owner and BDM get a Telegram briefing. A CV / “I am applying” mail is dropped.
4. First, `/help` the ops bot so it records your chat id.

---

## 3. WhatsApp last (Meta, half a day)

HTTPS is already in place. WhatsApp Cloud API still needs a Meta app.

1. [Meta for Developers](https://developers.facebook.com/) → app type **Business** → add **WhatsApp**.
2. WhatsApp → API Setup: note **Phone number ID**, **WhatsApp Business Account ID**, temporary token (then a system user permanent token).
3. n8n **Credentials** → WhatsApp Business Cloud (access token + IDs).
4. Workflow **Customer WhatsApp**:
   - **WhatsApp Trigger** (or Webhook if you wire Meta by hand).
   - Subscribe to `messages`.
   - Ignore echo/status payloads (`statuses` vs `messages`).
   - HTTP Request → `http://agents:8000/departments/growth` for chat; Switch to `internal-ops` if the text looks like a receipt/Paystack/VAT.
   - **WhatsApp** send text: `output_text` (keep it short; WhatsApp is not Markdown-friendly — a Code node that strips headings helps).
5. In Meta webhook config, paste n8n’s **production** callback URL and verify token. Publish the n8n workflow **before** Meta’s verify GET, or verification fails.
6. For messages you send first (outside the 24h window) you need a **template** approved in WhatsApp Manager. Session replies inside 24h can be free-form.

Use the test number first. Move to a real Nigerian number when the test loop works. One number = the company.

On that number, n8n routes customers only:

| Message starts with | Department |
| --- | --- |
| `/community` or `/cm` | community |
| `/growth` | growth |
| `/crm` | crm |
| none, 1:1 | growth (CRM upsert on every DM with a phone) |
| `/accounts` `/ops` `/legal` `/seo` `/social` `/today` `/file` `/approve` | refused (`access_denied`) — staff use ops Telegram |

Student rooms are **Academy Telegram**, not this WhatsApp number. Cloud API Business numbers cannot be added to ordinary WhatsApp groups. Keep this number for 1:1 customers. Add the Academy bot to the group; the `lms` mandate chat id binds on join. Do not create a second WhatsApp number for community.

Intern field missions: ops Telegram. Write what happened in your own words, or reply to the morning ping the same way. Do not mix intern debriefs and customer support on the WhatsApp number.

---

## 4. How the three fit together

```
Customer WhatsApp/Email ──► n8n ──► Go department ──► n8n ──► same channel
                                      │
                                      └──► Telegram (you see a copy)
You Telegram ──► n8n ──► Go department ──► Telegram
Agents among themselves: n8n HTTP only (never WhatsApp/Telegram as the bus)
```

Validation loop: Telegram `/validate` → `POST .../product-dev` with `context_data.action`. Go files a Product job. Accept writes hypothesis, mission, or evidence onto the project Card. Telegram/email a mission to a field phone is later.

When a new flow is described in Cursor, add or edit a JSON file under `n8n/workflows/` and run `scripts/sync-n8n-workflows.sh`. Import deactivates; the script republishes webhooks **and** Execute Workflow children (Books write, CRM upsert, Email outbox), then restarts n8n so Telegram/WhatsApp bind. Tokens still go in n8n **Credentials**, not in those JSON files.

---

## 5. Order to actually click

1. Import **Smoke: growth HTTP** (`scripts/sync-n8n-workflows.sh`) and Execute it. Confirm `output_text`.
2. Telegram bot + Ops workflow + getWebhookInfo clean.
3. **Smoke: send email** — Execute; confirm mail in `info@`.
4. WhatsApp is already live; keep using prefixes.
5. Email inbound is live: customer mail `info@` → CRM story on Office → CRM. Important → Telegram to owner/BDM. Nothing is sent. CVs are dropped.
6. Only then: intern mission on WhatsApp.

If a channel fails, check Caddy (`https://workers.themobileprof.com`), workflow published, and production vs test webhook URL before touching the Go worker. Ops Telegram inbound is Go (`/webhook/telegram-ops*`). Academy Telegram inbound is Go (`/webhook/telegram-academy*`). Books write, email outbox, and ads Place are Docker-only (`http://n8n:5678/webhook/books-write`, `…/email-outbox`, `…/ads-place`); Caddy 404s those on the public host. Other `/webhook*` stay on n8n. After a CLI import, n8n must be restarted or WhatsApp stays 404 even while the workflow looks published (morning ping can still send).
