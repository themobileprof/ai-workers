# FAQ

Durable answers. Add a `##` question when real people ask something this file does not cover. Live asks sit in Postgres until someone folds them here.

## Where is the full how-to for these workers?

Open Docs → **How you run this office** (`/admin/docs/howto`). That sheet walks each worker in complete sentences: when to Accept, when to Place, and when to use Cursor. The same map in the repo is `HOW_YOU_RUN.md`. Seat sheets stay under How you fit. Help? can fill a form; it never Accepts.

## How do I start or run a project?

Every bet uses the same base kit. The project page shows one next action at a time.

1. Open the project (or **Open a project**, then you land on Now).
2. Do the step on Now: Card (who pays + this week), Face, Decide (Ask placement, then Accept), Dates, then Work.
3. After those, Now shows this gate’s mission. Legal, Files, Deck, Ads, and SEO sit under Face, legal, files, deck, ads, SEO. **Help? walk this** fills the same form. It never Accepts.

Campus trainings are Dates, not Community. Chat never stamps the stage.

## How do I add someone to the office?

Owner only (BDM cannot add people):

1. Open People (`/admin/users`) → Add person.
2. Person tab: name, phone in `234…` form, a login they will remember, hours/week (6 is fine).
3. Desks tab: tick only the workers they will run. That tick is their login.
4. Click Add. Then open the project → Face → seat them as cofounder or assistant.

## Why do I get 403 on Legal or SEO?

1. Ask the owner to open People → your card → Desks.
2. Tick Legal and/or SEO.
3. Sign out and sign in again. Delivery is already on the Board rail for owner/BDM.

## What is Stamp? What does Decide mean?

Stamp is not a badge you collect. It is an old word for **your yes**.

A worker can only propose. The coloured label on a card (Idea, Testing, Selling…) is the **stage**. The stage does not change until you click **Accept**.

1. Open the project → **Decide** (the first tab).
2. Read the proposal. Click **Accept** if you agree — that yes is the stamp.
3. Click **Reject** to leave the stage as it is. Chat, Help?, and Telegram `/approve` never do this.

The stage then caps how many Delivery tasks that project may hold: idea 1, testing 3, selling 5, fundable 4, parked/killed 0.

On Legal, SEO, and a worker desk the same click is **Accept** or **Turn away**. When you Turn away, you may type an optional reason so the next draft on that desk and bet can avoid the same mistake.

## Does the clerk learn from chat?

It remembers facts you Accept and the optional reason you type when you Turn away. It does not train the model on those chats. Owner and BDM read the labeled rows at Docs → Episodes (`/admin/episodes`). Durable how-to still belongs in `faq.md`. Repeating Turn-away reasons belong in a Go checker or that FAQ, after you download `/admin/episodes/episodes.md`. Help? questions still fold through Docs → Asked. Class rooms and the customer WhatsApp number are not stored as episodes.

## Can Help? fill a form for me?

Yes. You can type on the page, or talk to **Help?** (bottom right — it used to say How?) — same result. The guide reads your intent (LLM) and picks a form from the desk catalog, then asks for each missing box. **Submit** posts that form. It never clicks **Accept**. New forms join the catalog; there is no keyword list to reprogram.

1. Open **Help?** (bottom right). Tap a chip or say what you need done.
2. Answer the next box it asks. Say **cancel** to stop.
3. Check the summary. Click **Submit** (or **Open form** and type it yourself).

## What is the difference between Help? and Ask?

**Help?** (bottom right) explains a button **or** walks the same form as the page. Submit in Help? posts that form. Ask on a worker desk is one of those forms — it files a **proposed** job. Chat a fix if needed. **Accept** or **Turn away** is still your yes or no. Help? never Accepts.

## How do I stop a delayed email or week plan?

Inbound info@ does not queue a send. Delivery plans wait 15 minutes (60 after 20:00 Africa/Lagos), then they write unless you stop them. A pending info@ draft (only if a human asked for one) still waits, then sends unless you stop it.

1. Ops Telegram: **`/stop`** or **`/kill`** drops the pending info@ draft and stops a delayed Delivery plan.
2. **`/approve`** still sends the info@ draft now.
3. Job chat **Turn away** stops a plan. **Accept** writes it now.

Stage, Legal send, and money above a cap stay a human click. Catalog-matched Files place themselves. An SEO Ask issues the pack URL and files offsite Delivery work the same way.

## How do I assign work this week?

1. Seat the person on the project Face tab (unless they are owner or BDM).
2. Open Delivery (`/admin/delivery`) → Add a task by hand, or Ask plan. Extra tasks sit on **Backlog** when the stage is full — Promote when a slot opens.
3. Or ops Telegram: write what happened, or `/today` from your People Telegram id. How many tasks you may hold depends on the project’s stage: idea 1, testing 3, selling 5, fundable 4, parked/killed 0. Hours/week on People is the ceiling. Customer WhatsApp cannot run Delivery.

## How do I onboard someone onto a bet?

1. People → their card: set hours/week.
2. Project → Face: pick them, seat cofounder or assistant, click Seat them.
3. Seat is not a login. Login is the desk tick on People.

## Why was the ops Telegram bot silent when I replied to “Today on the desk”?

A reply to the 08:30 card is Delivery. A field paragraph (hospital, training, partner, spend) is also Delivery even if the last desk was Accounts or you attached a PDF. Other unprefixed text picks one desk and does the work in that chat. Prefixes are optional shortcuts. Chat never Accepts.

## What does /approve do?

On ops Telegram it only sends the pending info@ email draft. `/kill` drops that draft. It does not Accept a contract, pitch deck, delivery plan, project gate, or hire. Recruiting is closed.

## How do I talk to the Academy / community bot?

Student rooms are Academy Telegram, not WhatsApp groups (Cloud API cannot join ordinary groups). Owner sets a mandate on `/admin/community`. Add the Academy bot to the group — the `lms` chat id binds on join. `/cm` or `/community` on the Academy bot. Payment: DM that bot the email on the LMS account; never quote receipts in the group. Ops prefixes on that bot are refused. Do not add the ops bot to class.

## How do I file an NDA?

Tick Legal on the handler. Workers → Legal → Ask for the draft you need. Wait for the proposed job. Chat a fix. Accept on the job or on `/admin/legal`. Copy the body from the Legal book if you need the document. The worker cannot send it.

## How does customer WhatsApp answer product questions?

The front desk is Growth. Every 1:1 message is sales. Anyone can DM; there is no number allowlist. That turn attaches every public product from the project Cards (name, one-liner, URL, and the Cells and Lead lines when the SEO tab has them). Later messages stay on that product until they name another. The clerk asks at most one missing fact — what they need, where they are, or what role they have — and appends `Cell: place × role × job` on the CRM note. A form on the site that opens WhatsApp with those answers is the same person. Academy course questions also get the live LMS catalog. The clerk must not invent a price and must not say “bet”. Customers hear product, offer, or project. WhatsApp still cannot run a pitch-deck or ads session.

## How do I rank a social post?

Open the Social book at `/admin/social`. After Grok Bot posts and the live URL is on the card, save a rank from 1 to 5. An optional note stays with that rank. The next draft prefers the content types you ranked 4 or 5. Generate next post on that page, or wait for the 10:00 cycle. You do not Accept a Social draft. The clerk must not invent a city or a price. Customer WhatsApp stays Growth.

## How do I ask for a pitch deck?

Tick Growth. Write the Card one-liner first. Open the project → Deck → Start session, or `/growth Pitch deck for HomeGauge` on ops Telegram. Chat each Kawasaki slide until the copy is right. The markdown pack updates every turn — download it or give Cursor the URL. You paste into Slides. Export a PDF and `/file` it under **product**. The clerk cannot send or invent traction. Chat never Accepts. Paste into `/legal` if you need a claims review — Legal does not write the plan. Customer WhatsApp cannot run this session.

## How do I ask for Search ads?

Tick Growth. Write the Card one-liner and a public URL first. Open the project → Ads → Start ads session, or `/growth Search ads for HomeGauge` on ops Telegram. Chat the six steps: final URL, geo/keyword test cells, keywords, headlines (≤30), descriptions (≤90), then Pexels queries. Accept on Growth, then either follow **Book it yourself** in the Google Ads or Meta UI from the pack, or **Place** on Google Search or Meta. Do not do both for the same channel. n8n holds Google Ads and Facebook Ads OAuth. Google sunset developer tokens on 9 September 2026; API access is the Cloud project that owns the Google Ads credential (enable the Google Ads API, then apply for Explorer or higher). Discovery Place is a cheap probe on campaign `{slug}-discovery` — platform-minimum daily in the account currency (usually NGN for Nigerian Google Ads), never more than remaining funds divided by 30 (about one month — four weekly iterations), every test cell, exact match, Google Search only, all Lagos hours for a week so weekday vs weekend and morning/evening can show. After paid cells run, a Product job proposes the few winning Search segments (geo plus keyword theme, not age or gender). Accept on Product writes those segments onto the Card; it does not mark the bet mature and it does not Place. When you set Ads spend to Mature on the Card, Place uses a separate campaign `{slug}`, remaining funds divided by 30, and only those cells. 07:00 Lagos then pauses a cell that spent with 0 clicks, and turns off dayparts that wasted while another daypart got clicks. Conversions wait two weeks, and only if a conversion already exists. Place stamps `utm_campaign` to that campaign name. GA4 last 7 days of paid sessions and a funnel of events that already fire land on the Growth book (property id on Defaults → Traffic; funnel from the bet Card / `TRAFFIC.md`, else Defaults → Ads). After the morning pull, a proposed **Paid traffic glance** job quotes those numbers — it does not Place. Go drops a city or keyword that is not on the Card. Ask `/growth How are the HomeGauge ads doing in GA4?` for the same read-only note. Account ids live on Defaults → Ads; a daily ceiling there is optional unless the account does not report remaining funds. Go never holds those tokens. Campaigns start paused unless you set ENABLED. Chat never Places and cannot invent a city. Test cells are named places plus query themes already on the Card — not age or gender. Search the Pexels phrases yourself and `/file` stills under **product**. Do not generate faces. Customer WhatsApp cannot run this session.

## How do I ask for SEO copy?

There is no SEO worker. Put the public URL and GitHub repo on the project Card. Open that repo in Cursor. Copy `.cursor/rules/onsite-seo.mdc` and `.cursor/rules/traffic.mdc` from this office if they are missing. Copy `TRAFFIC.md` to the repo root (skeleton: office `guide/TRAFFIC.md`) — that file coordinates SEO phrases, cells (place × person × job), the first-party form, the ads landing, and GA4 funnel events while Cursor builds the site. Paste the Funnel, Cells, and Lead lines onto the SEO tab so the WhatsApp clerk and Search ads share them. Send a screenshot of Google Trends, Meta Ad Library, Keyword Planner, or Clarity on ops Telegram with the tool and the bet in the caption. The reply is the reading. Open the SEO tab only to paste a Cells line when you want that place on the card. Social copy is finished in the same kind of reply. The Growth book is for a deck you paste into Slides, and for ads you book or Place. Walk cite → FAQ → schema → title/meta → form from the designed page. The form opens WhatsApp (or info@ when the number is blank) and the clerk files the cell on CRM. The visible page is the source of truth. Offsite listings you already have: add a Delivery task. Do not invent ChatGPT citations. GA4 and Search Console last-28-days arrive from n8n; quote only those snapshots. `/seo` on ops Telegram says the worker is gone. Customer WhatsApp still refuses the prefix.

## Why can’t I see the Board?

Board is owner and BDM. Handlers land on Workers. Project faces should not see the whole office. If you should be BDM, ask the owner to change your People seat.

## How do I change Zoho or Paystack ids?

Each vendor has its own form. Saving one tab does not wipe the others.

1. Open Defaults (`/admin/settings`) → the tab for that vendor (Company, Zoho, Paystack, Drive).
2. Click **Amend this group**. Paste only those fields. These are ids, not secrets.
3. Click **Save this group**. API tokens stay in the VM `.env` or n8n Credentials — never on this page.

## Someone sent a CV. Do we hire them in HR?

No. Recruiting is closed. Onboard people you already know via People + Face. Inbound CVs to info@ are dropped. Nothing is filed and nobody is pinged.

## How do meeting notes become tasks?

Fathom records the call. The webhook files a **proposed** Delivery plan. It does not write the board.

1. Put the bet slug in the calendar title (for example `academy weekly`).
2. Join with the notetaker on. After the recording is ready, open Delivery → **Job chat**.
3. Read the plan. Click **Accept** if the tasks and people are right. Extra items stay held — the stage still caps how many can be open.

Ops Telegram `/pm` still pastes notes by hand if Fathom missed a call. Do not chase this on customer WhatsApp. `/approve` is still only the info@ draft.

## How do I mark a delivery task done?

1. Open Delivery (`/admin/delivery`).
2. Click **Done** on the task (or **Skip**).
3. Or ops Telegram: write what happened in your own words. The clerk matches open tasks by title. Do not say `done 1`. Do not use `/approve`.

## What should a field person do?

1. Read this week’s mission on the project Card (named place, named people). The this-week line is the short version.
2. Go to the place. Bring named people back.
3. On ops Telegram, write the visit in your own words. The clerk logs CRM, Dates, Card notes, and spend from that paragraph.
4. You decide GO / PIVOT / KILL on the project. They often have no login. They are not a director of TheMobileProf.

## How do I follow up someone on CRM?

1. Telegram: `/crm follow up Apex` (name or company on the book). It reads the timeline and proposes the next step and a date. It does not send WhatsApp or email.
2. Open the person on `/admin/crm`, do the step, then **Log**.
3. Each morning, owner and BDM get a Telegram card for dates that are due or overdue. Empty book: no ping. It does not text the customer.

## How do I track a grant deadline?

1. Office → **Grants** → Add: name, deadline, fit, next action.
2. Or `/ops` with the fund name. That writes the same row. It does not submit the application.
3. Click **Done** after the action, or **Drop**.

## How do I file a PDF into the data room?

1. On ops Telegram, send the file with **`/file`**, or drop a PDF in that chat. The clerk downloads it, extracts text when the PDF has a text layer (otherwise vision reads the pages), summarizes what it is, then picks a folder. A caption may name the bet. If you ask a question in the caption, the office conductor may send it to Growth, Legal, or Accounts instead of only filing.
2. A catalog match files itself. Odd paths stay on Office → **Files** for Accept or Turn away.
3. Chat never writes Drive. Paste the Shared Drive id on Defaults first.

Office papers (CAC, TIN, bank letters) go under TheMobileProf, not a bet. Do not send class files to the Academy bot. Do not use `/approve`.

## How do I track a training, campus week, or dated event on a project?

1. Open the project → **Dates**.
2. Fill What, start date, Where, Who, and success. Leave “Set as this week’s line” ticked if this is the agenda. Click **Save date**.
3. Click **Add task on Delivery** for the work. After it happened, click **Delivered**.

Seat campus helpers on Face as assistant. Do not put this in Community (those are Telegram student rooms). Do not use `/approve`.

## How do I save this week’s mission?

1. Open the project → **Card**.
2. Hypothesis: what must be true this gate. Mission: named place, named people. Due if you have one.
3. Save. Field humans still go to the place. GO / PIVOT / KILL is Accept on Decide. Do not nag this on customer WhatsApp.

## How do I record spend on a bet?

1. Open the project → **Card**.
2. Paste this month’s figure in NGN from Books. Do not compute VAT here.
3. Board shows that figure on the card. Tracking categories in Books come later.
