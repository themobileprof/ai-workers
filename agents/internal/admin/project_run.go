package admin

import (
	"strconv"
	"strings"

	"github.com/samuel/ai-workers/agents/internal/journeys"
)

// RunStep is one base-kit action on a project. Same sequence for every bet.
type RunStep struct {
	ID     string
	Kind   string
	Title  string
	Why    string
	Detail string
	How    []string
	Href   string
	Button string
	Help   string
	Stamp  string
	Done   bool
	Now    bool
}

func (s RunStep) StampClass() string {
	switch s.Stamp {
	case "done":
		return "ok"
	case "now":
		return "brass"
	default:
		return "dark"
	}
}

func (s RunStep) StampLabel() string {
	switch s.Stamp {
	case "done":
		return "done"
	case "now":
		return "now"
	default:
		return "next"
	}
}

type runInput struct {
	Project   Project
	Drafts    []LegalDraft
	Decks     []GrowthDeck
	Filings   []FileFiling
	Items     []WorkItem
	Events    []ProjectEvent
	CanLegal  bool
	CanGrowth bool
}

func projectRun(in runInput) []RunStep {
	p := in.Project
	base := "/admin/projects/" + strconv.FormatInt(p.ID, 10)
	name := strings.TrimSpace(p.Name)
	if name == "" {
		name = "this project"
	}
	hasWork := len(in.Items) > 0
	placed := strings.TrimSpace(p.Journey) != "" && strings.TrimSpace(p.Gate) != ""

	placeWhy := "Ask placement. Accept on Decide is your yes. Chat never Accepts."
	if p.Proposal != nil {
		placeWhy = "A proposal is waiting. Open Decide and Accept or Reject."
	}

	steps := []RunStep{
		{
			ID: "card", Kind: "Must", Title: "Write the card",
			Why:  "Name, who pays, and this week’s line. Customers still buy from TheMobileProf.",
			How:  []string{"Open Card.", "Fill the one-liner if empty. Write this week’s line.", "Hypothesis: what must be true. Mission: named place, named people. Spend this month from Books if you have it.", "Click Save card."},
			Href: base + "?tab=card", Button: "Open Card",
			Help: "Write this week’s line on " + name,
			Done: strings.TrimSpace(p.OneLiner) != "" && strings.TrimSpace(p.Notes) != "",
		},
		{
			ID: "face", Kind: "Must", Title: "Seat a face",
			Why:  "Someone on People must own the week. Seat is not a login.",
			How:  []string{"They must already be on People.", "Pick them, seat cofounder or assistant.", "Click Seat them."},
			Href: base + "?tab=face", Button: "Open Face",
			Help: "Seat someone on Face for " + name,
			Done: len(p.Members) > 0,
		},
		{
			ID: "place", Kind: "Must", Title: "Place on a journey",
			Why:  placeWhy,
			How:  []string{"Open Decide. Click Ask placement if there is no proposal.", "Read the suggested gate.", "Click Accept if you agree — that writes the stage."},
			Href: base + "?tab=stamp", Button: "Open Decide",
			Help: "Ask placement for " + name,
			Done: placed && p.Proposal == nil,
		},
		{
			ID: "dates", Kind: "Must", Title: "Put a date on it",
			Why:  "A campus week, field week, or launch that survives This week changing.",
			How:  []string{"Open Dates.", "Fill What, start date, Where, Who, success.", "Leave Set as this week’s line ticked if this is the agenda. Save date."},
			Href: base + "?tab=dates", Button: "Open Dates",
			Help: "Add a date on " + name,
			Done: len(in.Events) > 0,
		},
		{
			ID: "work", Kind: "Must", Title: "Give someone work",
			Why:  "One Delivery task. Stage caps how many. Pace is hours/week on People.",
			How:  []string{"Open Work.", "Type the task, pick who (they should be on Face).", "Click Add task. Extra work sits on Backlog when the stage is full — Promote when a slot opens."},
			Href: base + "?tab=work", Button: "Open Work",
			Help: "Add a task on " + name,
			Done: hasWork,
		},
	}

	if placed {
		if g, ok := journeys.LookupGate(p.Journey, p.Gate); ok {
			steps = append(steps, RunStep{
				ID: "gate", Kind: "This gate", Title: g.Label,
				Why:    g.DoneWhen,
				Detail: g.Mission,
				How:    []string{"Write this week’s mission on Card if it is empty.", "Send a human if it needs the street. Bring names back.", "When the proof is real, Ask placement again — then Accept on Decide."},
				Href:   base + "?tab=card", Button: "This week’s line",
				Done: strings.TrimSpace(p.Notes) != "" && hasWork && len(p.Members) > 0,
			})
		}
	}

	legal := RunStep{
		ID: "legal", Kind: "As needed", Title: "Paper if someone is in",
		Why:  "NDA or contractor. Copy the text yourself. It does not email.",
		How:  []string{"Open Legal.", "Pick the paper and the other party. Ask draft.", "Accept or Turn away when it appears."},
		Href: base + "?tab=legal", Button: "Open Legal",
		Help: "Ask a legal draft for " + name,
		Done: len(in.Drafts) > 0,
	}
	if !in.CanLegal {
		legal.Detail = "Legal clerk is off until the LLM env is set, or you need the Legal desk tick."
	}
	steps = append(steps, legal)

	steps = append(steps, RunStep{
		ID: "files", Kind: "As needed", Title: "File the evidence",
		Why:  "Ops Telegram /file or a PDF. Accept on Files writes Drive. Chat never files.",
		How:  []string{"Send the file on ops Telegram with /file.", "A catalog match files itself. Odd paths stay here for Accept.", "Open Files on this project if you need to check."},
		Href: base + "?tab=files", Button: "Open Files",
		Done: len(in.Filings) > 0,
	})

	seo := RunStep{
		ID: "seo", Kind: "As needed", Title: "Name the public page in Cursor",
		Why:  "Onsite SEO is Cursor in the bet repo. Walk cite, FAQ, schema, then title/meta from the designed page.",
		How:  []string{"Put the public URL and GitHub repo on Card.", "Open that repo in Cursor. Copy .cursor/rules/onsite-seo.mdc and traffic.mdc if they are missing. Copy TRAFFIC.md to the repo root.", "Paste the Funnel, Cells, and Lead lines from TRAFFIC.md onto the SEO tab. The form opens WhatsApp; the clerk files the cell on CRM."},
		Href: "/admin/docs/seo", Button: "Open SEO sheet",
		Help: "Onsite SEO for " + name,
		Done: strings.TrimSpace(p.URL) != "" && strings.TrimSpace(p.GitRepo) != "",
	}
	if strings.TrimSpace(p.URL) == "" && !seo.Done {
		seo.Detail = "Skip until there is a public URL on Card."
	}
	steps = append(steps, seo)

	pitchN, adsN := 0, 0
	for _, d := range in.Decks {
		if d.Kind == "ads" {
			adsN++
		} else {
			pitchN++
		}
	}
	deck := RunStep{
		ID: "deck", Kind: "As needed", Title: "Pitch deck from the Card",
		Why:  "Chat Growth one Kawasaki slide at a time from the Card. The pack updates every turn. Growth cannot send or invent traction.",
		How:  []string{"Write the Card one-liner first.", "Open Deck. Start a session and chat each slide.", "Download the pack or give Cursor the URL. Export a PDF and /file it under product. Turn away if a fact is invented."},
		Href: base + "?tab=deck", Button: "Open Deck",
		Help: "Ask a pitch deck for " + name,
		Done: pitchN > 0,
	}
	if strings.TrimSpace(p.OneLiner) == "" && !deck.Done {
		deck.Detail = "Skip until the Card has a one-liner."
	}
	if !in.CanGrowth {
		if deck.Detail != "" {
			deck.Detail += " "
		}
		deck.Detail += "Growth clerk is off until the LLM env is set, or you need the Growth desk tick."
	}
	steps = append(steps, deck)

	ads := RunStep{
		ID: "ads", Kind: "As needed", Title: "Search ads from the Card",
		Why:  "Chat Growth Google Search RSA copy, geo/keyword test cells, and Pexels queries. Accept, then either follow Book it yourself or Place from the desk. The clerk cannot spend from chat.",
		How:  []string{"Need a one-liner and a public URL.", "Open Ads. Start a session. Chat URL, cells, keywords, headlines, descriptions, then Pexels queries.", "Accept the pack. Follow the Ads UI steps, or Place on Google Search or Meta — not both for the same channel. Discovery Place is a cheap probe on `{slug}-discovery`. Mature Place is `{slug}` after you mark the Card mature with winning Search segments. Search Pexels yourself and /file stills under product."},
		Href: base + "?tab=ads", Button: "Open Ads",
		Help: "Ask Search ads for " + name,
		Done: adsN > 0,
	}
	if strings.TrimSpace(p.OneLiner) == "" && !ads.Done {
		ads.Detail = "Skip until the Card has a one-liner."
	}
	if strings.TrimSpace(p.URL) == "" && !ads.Done {
		if ads.Detail != "" {
			ads.Detail += " "
		}
		ads.Detail += "Skip until the Card has a public URL."
	}
	if !in.CanGrowth {
		if ads.Detail != "" {
			ads.Detail += " "
		}
		ads.Detail += "Growth clerk is off until the LLM env is set, or you need the Growth desk tick."
	}
	steps = append(steps, ads)
	return finishRun(steps)
}

func finishRun(steps []RunStep) []RunStep {
	mustLeft := 0
	for _, s := range steps {
		if s.Kind == "Must" && !s.Done {
			mustLeft++
		}
	}
	nowSet := false
	for i := range steps {
		if steps[i].Done {
			steps[i].Stamp = "done"
			steps[i].Now = false
			continue
		}
		if steps[i].Kind == "As needed" && mustLeft > 0 {
			steps[i].Stamp = "later"
			continue
		}
		if !nowSet {
			steps[i].Now = true
			steps[i].Stamp = "now"
			nowSet = true
			continue
		}
		steps[i].Stamp = "later"
	}
	return steps
}

func runMustLeft(steps []RunStep) int {
	n := 0
	for _, s := range steps {
		if s.Kind == "Must" && !s.Done {
			n++
		}
	}
	return n
}

func (p Project) Shelved() bool {
	return p.Stage == "parked" || p.Stage == "killed"
}

func (p Project) NextDo() string {
	if p.Stage == "killed" {
		return "Killed. No work until you Accept a new stage."
	}
	if p.Stage == "parked" {
		return "Parked. No work until you Accept a new stage."
	}
	if p.Proposal != nil {
		return "A placement is waiting. Open Decide."
	}
	if strings.TrimSpace(p.OneLiner) == "" || strings.TrimSpace(p.Notes) == "" {
		return "Write this week’s line on the Card."
	}
	if len(p.Members) == 0 {
		return "Seat someone on Face."
	}
	if strings.TrimSpace(p.Journey) == "" || strings.TrimSpace(p.Gate) == "" {
		return "Place this on a journey."
	}
	if p.NextEvent != nil {
		title := strings.TrimSpace(p.NextEvent.Title)
		when := p.NextEvent.WhenLabel()
		if when != "" && title != "" {
			return when + " · " + title
		}
		if title != "" {
			return title
		}
	}
	if notes := strings.TrimSpace(p.Notes); notes != "" {
		return notes
	}
	return "This week is set."
}

func (p Project) NextHref() string {
	if p.ID <= 0 {
		return "/admin/projects"
	}
	base := "/admin/projects/" + strconv.FormatInt(p.ID, 10)
	if p.Shelved() || p.Proposal != nil {
		return base + "?tab=stamp"
	}
	if strings.TrimSpace(p.OneLiner) == "" || strings.TrimSpace(p.Notes) == "" {
		return base + "?tab=card"
	}
	if len(p.Members) == 0 {
		return base + "?tab=face"
	}
	if strings.TrimSpace(p.Journey) == "" || strings.TrimSpace(p.Gate) == "" {
		return base + "?tab=stamp"
	}
	if p.NextEvent != nil {
		return base + "?tab=dates"
	}
	return base + "?tab=now"
}

// RunLabel is a short gap list for Board (no extra queries).
func (p Project) RunLabel() string {
	var gaps []string
	if strings.TrimSpace(p.OneLiner) == "" || strings.TrimSpace(p.Notes) == "" {
		gaps = append(gaps, "Card")
	}
	if len(p.Members) == 0 {
		gaps = append(gaps, "Face")
	}
	if strings.TrimSpace(p.Journey) == "" || p.Proposal != nil {
		gaps = append(gaps, "Decide")
	}
	if p.NextEvent == nil {
		gaps = append(gaps, "Dates")
	}
	if len(gaps) == 0 {
		return ""
	}
	return strconv.Itoa(len(gaps)) + " of the base kit still empty"
}
