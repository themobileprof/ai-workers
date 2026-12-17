# Traffic — {Bet name}

Legal name: **TheMobileProf Technologies**. Campaign name (ads) is the slug `{slug}`.

This file is the brief Cursor follows while it builds pages, the first-party lead form, events, and ads landings. Cursor builds the site from it. A human pastes the Funnel line, the Cells line, and the Lead line onto the project SEO tab so the office matches the site. The Growth clerk on customer WhatsApp reads those Card lines, asks for one missing fact, and files the person on CRM.

Update this file in the **same diff** as a new public URL, a new form field, or a new GA4 / `gtag` event. Do not list an event the code does not fire.

Copy this file to the public site repo root as `TRAFFIC.md`. Copy `.cursor/rules/traffic.mdc` and `.cursor/rules/onsite-seo.mdc` from the office into that repo. Set `alwaysApply: true` on `traffic.mdc` there.

## Offer

- One-liner (same as the project Card):
- Who pays:
- Public URL:
- Primary CTA (button text already on the page):
- WhatsApp number (E.164, only if TheMobileProf already publishes it):

## Cells (place × person × job)

One niche per cell. Every place and role must already appear on the designed page or the one-liner. Paste this line onto the Card field **Cells**.

```
Ikeja × estate agent × inspection report | Abuja × landlord × inspection report
```

A cell is a hypothesis. The clerk records a place the customer names even when it is absent from this list. The page describes only places the copy already serves.

## Search (one phrase per URL)

| URL | Primary phrase | Role | Notes |
| --- | --- | --- | --- |
| `/` | | gap / aligned / brochure | From the designed H1 and body only |

Negatives (from the copy, not invented):

## What counts as a conversion

These are ordered. The first item is the product-market fit signal for that cell.

1. **Qualified conversation.** The person named the job and a place or a role, and they asked for the next step. The WhatsApp clerk writes that on the CRM note as `Cell: place × role × job`.
2. **Lead.** The first-party form submitted with a name and a phone. Event `generate_lead`. The same phone on WhatsApp is the same person.
3. **WhatsApp start.** They tapped the button. Event `whatsapp_click`. This opens the clerk.
4. **Arrival.** `session_start` and `page_view`. They saw the page.

## Funnel (GA4 events that already fire)

Paste this line onto the project Card (`funnel_steps`). Add `WhatsApp:whatsapp_click` and `Lead:generate_lead` only after the button and the form exist in this repo.

```
Session:session_start, Landing:page_view
```

## Form (first-party)

Build the form on this site. The form collects the Lead fields and then opens the channel the office already files on CRM.

Fields, in this order: name, phone, place, role, and what they need. Paste the same list onto the Card field **Lead**. A short consent line says TheMobileProf will reply on WhatsApp about this product.

On submit, fire `generate_lead`, keep `utm_source`, `utm_medium`, `utm_campaign`, and `utm_content` from the page query string, and open WhatsApp with those answers in the first message when the WhatsApp number above is filled:

`https://wa.me/{number}?text={name, place, role, need, product name}`

When the number is blank, submit opens a mailto to the company info@ address already printed on the site. The clerk and CRM already file that inbox. Leave the number blank until a human pastes the real one.

## Ads landing

- Final URL is the Card public URL. Discovery Place stamps `utm_campaign` to `{slug}-discovery`. Mature Place stamps `utm_campaign` to `{slug}` after a human marks the Card mature. `utm_content` is the geo and theme cell.
- Geo and keyword tests use words already in Offer, Cells, or on the page. Cells are named places plus a person and a job. They are not age or gender.

## Measurement the office already runs

Cursor does not call keyword tools, Trends, or analytics APIs. Search Console and GA4 snapshots land on the office desk. A Microsoft Clarity snippet may be added only when a human pastes the project id here:

- Clarity project id:

## Screenshots

Google Trends, Meta Ad Library, Keyword Planner, and a Clarity heatmap have no feed this office trusts. On ops Telegram, send the screenshot with the tool and the bet in the caption. The reply quotes only labels, numbers, dates, and places that are visible, and that quote is the reading. Open the project SEO tab only when you want to paste a Cells line from it. A bare photo with no tool name stays a receipt. A customer WhatsApp photo is their document, not an office chart.

## Do not

- Invent volume, rankings, cities, or a checkout the site does not have.
- Treat this file as live GA4 numbers. Those snapshots live on the office desk.
- Publish, merge, or spend. Humans review the diff.
- Embed a third-party form, a second analytics suite, or a heatmap vendor.
