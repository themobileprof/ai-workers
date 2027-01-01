package admin

// guideReads returns numbered “Read” pointers for a worker slug or book page.
func guideReads(kind string) []DeskLink {
	var out []DeskLink
	if meta, ok := lookupDoc(kind); ok {
		out = append(out, DeskLink{
			Href:  meta.Href(),
			Label: meta.Title + " sheet",
			Why:   shortDocWhy(kind, meta.Summary),
		})
	}
	switch kind {
	case "accounts":
		out = append(out,
			DeskLink{Href: "/admin/settings?tab=zoho", Label: "Zoho ids", Why: "Chart of accounts numbers n8n uses on every Books write."},
		)
	case "community":
		out = append(out,
			DeskLink{Href: "/admin/community", Label: "Mandates", Why: "One form per Academy Telegram room. Not campus trainings."},
		)
	case "legal":
		out = append(out,
			DeskLink{Href: "/admin/legal", Label: "Legal book", Why: "Accept lives here. Copy the text; it does not email anyone."},
		)
	case "seo":
		out = append(out,
			DeskLink{Href: "/admin/settings?tab=seo", Label: "Search Console / GA4", Why: "Property ids n8n uses for the daily pulls. ga4-read must be a Viewer on GA4 and a user on Search Console."},
			DeskLink{Href: "/admin/projects", Label: "Projects", Why: "Public URL, GitHub repo, and the Funnel, Cells, and Lead lines from TRAFFIC.md. Cursor opens that repo. WhatsApp reads the same lines."},
		)
	case "social":
		out = append(out,
			DeskLink{Href: "/admin/social", Label: "Social book", Why: "Live posts and 1–5 ranks. The next draft reads this page."},
			DeskLink{Href: "/admin/projects", Label: "Projects", Why: "The Card one-liner, public URL, and Cells line are the facts a post may use."},
		)
	case "growth":
		out = append(out,
			DeskLink{Href: "/admin/growth", Label: "Growth book", Why: "Accept lives here. Download the deck pack or give Cursor the URL."},
			DeskLink{Href: "/admin/settings?tab=ads", Label: "Ads + funnel", Why: "Account ids, optional daily ceiling, and company-wide funnel fallback. Prefer the Funnel line on each bet Card (TRAFFIC.md). GA4 property id is on Traffic."},
			DeskLink{Href: "/admin/settings?tab=seo", Label: "GA4 property", Why: "Same ga4-read Viewer used for paid sessions and the funnel."},
		)
	case "delivery":
		out = append(out,
			DeskLink{Href: "/admin/delivery", Label: "Delivery", Why: "Today’s list. Done or Skip. Ask plan, then Accept on Job chat."},
			DeskLink{Href: "/admin/docs/project-face", Label: "Project face sheet", Why: "Seat on Face before someone gets work on this bet."},
			DeskLink{Href: "/admin/guide", Label: "FAQ · meeting notes", Why: "Fathom files a proposed plan. Accept here. Chat never writes the board."},
		)
	case "product-dev":
		out = append(out,
			DeskLink{Href: "/admin/projects", Label: "Projects", Why: "Run walks the base kit. Accept on Decide writes the stage."},
		)
	case "files":
		out = append(out,
			DeskLink{Href: "/admin/settings?tab=drive", Label: "Shared Drive id", Why: "Paste the id on this Defaults tab before Accept writes Drive."},
			DeskLink{Href: "/admin/docs/desk", Label: "Company desk sheet", Why: "Files is an Office book for owner/BDM, not a handler desk."},
		)
	case "hr":
		out = append(out,
			DeskLink{Href: "/admin/users", Label: "People", Why: "Roster and login. Applicants are not that."},
			DeskLink{Href: "/admin/guide", Label: "FAQ", Why: "Recruiting is closed. Inbound CVs go to Growth, not a hire."},
		)
	case "handler", "desks":
		out = append(out,
			DeskLink{Href: "/admin/docs", Label: "Docs index", Why: "How you fit, then the sheet that matches your People card."},
		)
	}
	if kind != "hr" && kind != "files" && kind != "social" {
		out = append(out, DeskLink{
			Href:  "/admin/docs/handler",
			Label: "Running a worker",
			Why:   "Ask, wait, then Accept. Chat and Help? never Accept.",
		})
	}
	out = append(out, DeskLink{
		Href:  "/admin/docs/you",
		Label: "How you fit",
		Why:   "Which desks you see after login.",
	})
	return dedupeLinks(out)
}

func shortDocWhy(kind, summary string) string {
	switch kind {
	case "accounts":
		return "What the classifier may name. It never computes VAT."
	case "social":
		return "Organic posts and the ranks that teach the next draft. Grok Bot posts; you rank."
	case "growth":
		return "Replies, copy, and a pitch-deck session when you ask. It cannot send WhatsApp or email itself."
	case "community":
		return "Academy Telegram rooms. WhatsApp Cloud API cannot join ordinary groups."
	case "crm":
		return "The conversion book. WhatsApp, info@, calls, and /crm file a timeline. It does not send."
	case "legal":
		return "Specimens for NDAs. The worker cannot send the document."
	case "seo":
		return "Onsite SEO is Cursor in the bet repo. Visible page is the source of truth."
	case "delivery":
		return "Stage caps how many tasks. Fathom notes still need Accept."
	case "internal-ops":
		return "/ops reaches the worker. /ops legal stays chat-only; filing is /legal."
	case "product-dev":
		return "/validate proposes Card fields and a gate. Accept on Product writes the Card; Decide writes the stage."
	case "files":
		return "Catalog match files itself. Unsure waits for Accept. n8n writes Drive."
	case "handler":
		return "Ask, wait, then Accept. Chat never Accepts."
	default:
		if summary != "" {
			return summary
		}
		return "Specimens and what this worker must not do."
	}
}

func prependLink(out []DeskLink, first DeskLink) []DeskLink {
	return dedupeLinks(append([]DeskLink{first}, out...))
}

func dedupeLinks(in []DeskLink) []DeskLink {
	seen := map[string]bool{}
	var out []DeskLink
	for _, l := range in {
		if l.Href == "" || seen[l.Href] {
			continue
		}
		seen[l.Href] = true
		out = append(out, l)
	}
	return out
}
