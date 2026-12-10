package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/samuel/ai-workers/agents/internal/llm"
)

// TodayCard is one ranked item on Today. Accept / Done stay as human stamps via Href or AcceptHref.
type TodayCard struct {
	ID         string
	Kind       string // decide | due | loop | stale | feature | task
	Title      string
	Detail     string
	Href       string
	AcceptHref string // POST target when the stamp is Accept on a desk job
	CloseHref  string // POST target for Close loop / due done with optional note
	AcceptID   int64
	LoopID     int64
	Desk       string
	Priority   int
	Stamp      string
	Noteable   bool
	Items      []WorkLoopItem
}

type TodayBundle struct {
	Cards   []TodayCard
	ChatID  string
	Thread  []OpsChatLine
	Ranked  bool
	Company Company
}

func deskJobHref(j DeskJob) string {
	return "/admin/desks/" + j.Desk + "?job=" + strconv.FormatInt(j.ID, 10)
}

func buildTodayCards(company Company, projects []Project, events []ProjectEvent, items []WorkItem, jobs []DeskJob, due []CRMContact, intents []FeatureIntent, loops []WorkLoop, skip map[string]map[int64]bool) []TodayCard {
	projectIDs := map[int64]bool{}
	projectByID := map[int64]Project{}
	for _, p := range projects {
		projectIDs[p.ID] = true
		projectByID[p.ID] = p
	}
	if skip == nil {
		skip = map[string]map[int64]bool{}
	}

	var cards []TodayCard
	for _, loop := range loops {
		enriched := loop
		var lines []string
		openSoft := 0
		decideN := 0
		for _, it := range loop.Items {
			if it.Label == "" {
				continue
			}
			lines = append(lines, it.Label)
			if it.Decide {
				decideN++
			} else if it.Open {
				openSoft++
			}
		}
		detail := trimDetail(pickText(loop.Summary, strings.Join(lines, " · ")), 180)
		if loop.ProjectName != "" {
			detail = strings.TrimSpace(loop.ProjectName + " · " + detail)
		}
		stamp := "Loop"
		if decideN > 0 {
			stamp = "Loop · Decide"
		}
		cards = append(cards, TodayCard{
			ID:        "loop-" + strconv.FormatInt(loop.ID, 10),
			Kind:      "loop",
			Title:     loop.Title,
			Detail:    detail,
			Href:      "/admin/#loop-" + strconv.FormatInt(loop.ID, 10),
			CloseHref: "/admin/loops/" + strconv.FormatInt(loop.ID, 10) + "/close",
			LoopID:    loop.ID,
			Priority:  8,
			Stamp:     stamp,
			Noteable:  true,
			Items:     enriched.Items,
		})
		_ = openSoft
	}

	for _, j := range jobs {
		if !j.Proposed() {
			continue
		}
		if skip["job"][j.ID] {
			continue
		}
		cards = append(cards, TodayCard{
			ID:         "job-" + strconv.FormatInt(j.ID, 10),
			Kind:       "decide",
			Title:      pickText(j.Title, j.DeskTitle()+" job"),
			Detail:     trimDetail(j.Summary, 160),
			Href:       deskJobHref(j),
			AcceptHref: "/admin/desks/" + j.Desk + "/jobs/" + strconv.FormatInt(j.ID, 10) + "/accept",
			AcceptID:   j.ID,
			Desk:       j.Desk,
			Priority:   10,
			Stamp:      "Decide",
			Noteable:   true,
		})
	}

	for _, e := range events {
		if !projectIDs[e.ProjectID] {
			continue
		}
		if skip["event"][e.ID] {
			continue
		}
		cards = append(cards, TodayCard{
			ID:        "event-" + strconv.FormatInt(e.ID, 10),
			Kind:      "due",
			Title:     e.Title,
			Detail:    strings.TrimSpace(e.ProjectName + " · " + e.WhenLabel() + kindVenue(e)),
			Href:      "/admin/projects/" + strconv.FormatInt(e.ProjectID, 10) + "?tab=dates",
			CloseHref: "/admin/projects/" + strconv.FormatInt(e.ProjectID, 10) + "/events/" + strconv.FormatInt(e.ID, 10) + "/delivered",
			Priority:  20,
			Stamp:     e.KindLabel(),
			Noteable:  true,
		})
	}

	for _, c := range due {
		if c.ProjectID > 0 && !projectIDs[c.ProjectID] {
			continue
		}
		if skip["crm"][c.ID] {
			continue
		}
		detail := strings.TrimSpace(c.NextAction)
		if c.NextActionBy != "" {
			if detail != "" {
				detail += " · by " + c.NextActionBy
			} else {
				detail = "By " + c.NextActionBy
			}
		}
		if c.ProjectName != "" {
			detail = strings.TrimSpace(c.ProjectName + " · " + detail)
		}
		cards = append(cards, TodayCard{
			ID:        "crm-" + strconv.FormatInt(c.ID, 10),
			Kind:      "due",
			Title:     pickText(c.Name, "CRM follow-up"),
			Detail:    trimDetail(detail, 160),
			Href:      "/admin/crm/" + strconv.FormatInt(c.ID, 10),
			CloseHref: "/admin/crm/" + strconv.FormatInt(c.ID, 10) + "/clear-due",
			Priority:  25,
			Stamp:     "CRM",
			Noteable:  true,
		})
	}

	for _, it := range items {
		if !it.Open() && !it.Queued() {
			continue
		}
		if it.ProjectID > 0 && !projectIDs[it.ProjectID] {
			continue
		}
		if skip["task"][it.ID] {
			continue
		}
		prio := 30
		if it.Queued() {
			prio = 35
		}
		detail := strings.TrimSpace(it.Project)
		if it.Due != "" {
			if detail != "" {
				detail += " · due " + it.Due
			} else {
				detail = "Due " + it.Due
			}
		}
		cards = append(cards, TodayCard{
			ID:        "task-" + strconv.FormatInt(it.ID, 10),
			Kind:      "task",
			Title:     pickText(it.Title, "Open task"),
			Detail:    trimDetail(detail, 160),
			Href:      "/admin/delivery",
			CloseHref: "/admin/delivery/items/" + strconv.FormatInt(it.ID, 10) + "/done",
			Priority:  prio,
			Stamp:     "Delivery",
			Noteable:  true,
		})
	}

	for _, p := range projects {
		if p.Proposal != nil {
			cards = append(cards, TodayCard{
				ID:       "prop-" + strconv.FormatInt(p.ID, 10),
				Kind:     "decide",
				Title:    p.Name + " placement",
				Detail:   "Proposal waiting — open Decide and Accept or Reject.",
				Href:     "/admin/projects/" + strconv.FormatInt(p.ID, 10) + "?tab=decide",
				Priority: 15,
				Stamp:    "Decide",
			})
		}
		if p.Stage == "parked" || p.Stage == "killed" {
			continue
		}
		if strings.TrimSpace(p.Notes) == "" && p.NextEvent == nil && p.Proposal == nil {
			cards = append(cards, TodayCard{
				ID:       "stale-notes-" + strconv.FormatInt(p.ID, 10),
				Kind:     "stale",
				Title:    p.Name + " has no this-week line",
				Detail:   "Open Card and write what this week is for.",
				Href:     "/admin/projects/" + strconv.FormatInt(p.ID, 10) + "?tab=card",
				Priority: 50,
				Stamp:    p.StageLabel(),
			})
		}
	}

	for _, f := range intents {
		if f.Status == "done" {
			continue
		}
		prio := 40
		if f.Status == "building" {
			prio = 45
		}
		detail := f.Description
		if f.ProjectName != "" {
			detail = f.ProjectName + " · " + detail
		}
		cards = append(cards, TodayCard{
			ID:       "feat-" + strconv.FormatInt(f.ID, 10),
			Kind:     "feature",
			Title:    "Wanted: " + f.Name,
			Detail:   trimDetail(detail, 180),
			Href:     "/admin/#features",
			Priority: prio,
			Stamp:    f.StatusLabel(),
		})
	}

	sortTodayCards(cards)
	_ = company
	_ = projectByID
	if len(cards) > 28 {
		cards = cards[:28]
	}
	return cards
}

func kindVenue(e ProjectEvent) string {
	if strings.TrimSpace(e.Venue) == "" {
		return ""
	}
	return " · " + e.Venue
}

func sortTodayCards(cards []TodayCard) {
	for i := 0; i < len(cards); i++ {
		for j := i + 1; j < len(cards); j++ {
			if cards[j].Priority < cards[i].Priority || (cards[j].Priority == cards[i].Priority && cards[j].Title < cards[i].Title) {
				cards[i], cards[j] = cards[j], cards[i]
			}
		}
	}
}

func trimDetail(s string, n int) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	if n <= 0 || len(s) <= n {
		return s
	}
	return strings.TrimSpace(s[:n-1]) + "…"
}

func pickText(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func (s *Server) rankTodayCards(ctx context.Context, company Company, cards []TodayCard, ops []OpsChatLine) ([]TodayCard, bool) {
	if s == nil || s.guide == nil || len(cards) < 2 {
		return cards, false
	}
	var b strings.Builder
	b.WriteString("Company: ")
	b.WriteString(company.LegalName)
	b.WriteString("\nRecent ops lines:\n")
	if len(ops) == 0 {
		b.WriteString("(none)\n")
	}
	for _, line := range ops {
		fmt.Fprintf(&b, "- %s: %s\n", line.Author, trimDetail(line.Body, 200))
	}
	b.WriteString("\nCards (reorder by what Samuel should do now; keep every id; JSON array of id strings only):\n")
	for _, c := range cards {
		fmt.Fprintf(&b, "- %s [%s] %s — %s\n", c.ID, c.Kind, c.Title, c.Detail)
	}
	llmCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	raw, err := s.guide.Complete(llmCtx, llm.Request{
		System: "You rank desk Today cards for a Lagos founder. Prefer decide stamps, then time-bound due items, then open loops from ops reportage, then stale ventures, then feature asks. Never invent ids. Reply with a JSON array of card id strings only.",
		Messages: []llm.Message{
			{Role: "user", Content: b.String()},
		},
		Plain: true,
	})
	if err != nil {
		log.Printf("today rank: %v", err)
		return cards, false
	}
	ordered := parseTodayRank(raw, cards)
	if len(ordered) == 0 {
		return cards, false
	}
	return ordered, true
}

func parseTodayRank(raw string, cards []TodayCard) []TodayCard {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	if i := strings.Index(raw, "["); i >= 0 {
		if j := strings.LastIndex(raw, "]"); j > i {
			raw = raw[i : j+1]
		}
	}
	var ids []string
	if err := json.Unmarshal([]byte(raw), &ids); err != nil {
		return nil
	}
	byID := map[string]TodayCard{}
	for _, c := range cards {
		byID[c.ID] = c
	}
	seen := map[string]bool{}
	var out []TodayCard
	for _, id := range ids {
		id = strings.TrimSpace(id)
		c, ok := byID[id]
		if !ok || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, c)
	}
	for _, c := range cards {
		if !seen[c.ID] {
			out = append(out, c)
		}
	}
	if len(out) != len(cards) {
		return nil
	}
	return out
}

func (s *Store) ListRecentOpsLines(ctx context.Context, limit int) ([]OpsChatLine, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
SELECT author, body FROM ops_chat_messages
WHERE chat_id NOT LIKE 'acad:%' AND chat_id NOT LIKE 'desk:%'
ORDER BY id DESC
LIMIT $1
`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var rev []OpsChatLine
	for rows.Next() {
		var line OpsChatLine
		if err := rows.Scan(&line.Author, &line.Body); err != nil {
			return nil, err
		}
		rev = append(rev, line)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev, nil
}

func deskChatID(userID int64, companySlug string) string {
	return fmt.Sprintf("desk:%d:%s", userID, normalizeSlug(companySlug))
}
