package admin

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/samuel/ai-workers/agents/internal/opschat"
)

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	u := s.requireAdmin(w, r)
	if u == nil {
		return
	}
	if !canOffice(u) {
		http.Redirect(w, r, afterLoginPath(*u), http.StatusSeeOther)
		return
	}
	companySlug := readCompanySlug(r)
	company := companyBySlug(companySlug)
	s.setCompanyCookie(w, company.Slug)

	users, _ := s.store.ListUsers(r.Context())
	allow, _ := s.store.WhatsAppAccounts(r.Context())
	settings, _ := s.store.Settings(r.Context())
	companies, _ := s.store.ListCompanies(r.Context())
	projects, _ := s.store.ListProjectsForCompany(r.Context(), company.Slug)
	events, _ := s.store.ListProjectEvents(r.Context(), 0, true)
	attachNextEvents(projects, events)
	companyEvents := filterEventsForProjects(events, projects)
	items, _ := s.store.ListWorkItems(r.Context(), 0, 0)
	filings, _ := s.store.ListFileFilings(r.Context(), 0, "")
	jobs, _ := s.store.ListDeskJobs(r.Context(), "", 40)
	grants, _ := s.store.ListGrants(r.Context())
	due, _ := s.store.ListDueCRMContacts(r.Context(), time.Now())
	intents, _ := s.store.ListFeatureIntents(r.Context(), company.Slug, 20)
	ops, _ := s.store.ListRecentOpsLines(r.Context(), 16)
	loops, _ := s.store.ListOpenWorkLoops(r.Context(), company.Slug, 20)
	for i := range loops {
		if enriched, err := s.store.enrichLoopItems(r.Context(), loops[i]); err == nil {
			loops[i] = enriched
		}
	}
	skip := map[string]map[int64]bool{
		"crm":   {},
		"event": {},
		"task":  {},
		"job":   {},
	}
	for _, loop := range loops {
		for _, it := range loop.Items {
			if skip[it.Kind] != nil {
				skip[it.Kind][it.RefID] = true
			}
		}
	}

	cards := buildTodayCards(company, projects, companyEvents, items, jobs, due, intents, loops, skip)
	cards, ranked := s.rankTodayCards(r.Context(), company, cards, ops)

	chatID := deskChatID(u.ID, company.Slug)
	thread, _ := s.store.ListOpsChat(r.Context(), chatID, 16)

	data := pageData{
		Title:          "Today",
		Nav:            "home",
		User:           u,
		Users:          users,
		Allowlist:      allow,
		UserCount:      len(users),
		SettingCount:   len(settings),
		Projects:       projects,
		Events:         companyEvents,
		Rollup:         buildRollup(projects, items, filings, jobs, grants),
		Companies:      companies,
		Company:        &company,
		TodayCards:     cards,
		TodayRanked:    ranked,
		FeatureIntents: intents,
		ChatID:         chatID,
		ChatThread:     thread,
	}
	if errMsg := strings.TrimSpace(r.URL.Query().Get("err")); errMsg != "" {
		data.Error = errMsg
	}
	data.Rollup.Contacts = s.store.CountOpenCRM(r.Context())
	s.render(w, "home", data)
}

func filterEventsForProjects(events []ProjectEvent, projects []Project) []ProjectEvent {
	ids := map[int64]bool{}
	for _, p := range projects {
		ids[p.ID] = true
	}
	var out []ProjectEvent
	for _, e := range events {
		if ids[e.ProjectID] {
			out = append(out, e)
		}
	}
	return out
}

func (s *Server) loopClosePOST(w http.ResponseWriter, r *http.Request) {
	u := s.requireAdmin(w, r)
	if u == nil {
		return
	}
	if !canOffice(u) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if !sameOrigin(w, r) {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	note := formCloseNote(r)
	if _, err := s.store.CloseWorkLoop(r.Context(), id, note, u.ID); err != nil {
		http.Redirect(w, r, "/admin/?err="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/admin/", http.StatusSeeOther)
}

func (s *Server) featureIntentPOST(w http.ResponseWriter, r *http.Request) {
	u := s.requireAdmin(w, r)
	if u == nil {
		return
	}
	if !canOffice(u) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	company := readCompanySlug(r)
	var projectID int64
	if v := strings.TrimSpace(r.FormValue("project_id")); v != "" {
		projectID, _ = strconv.ParseInt(v, 10, 64)
	}
	_, err := s.store.CreateFeatureIntent(r.Context(), company, projectID, r.FormValue("name"), r.FormValue("description"))
	if err != nil {
		http.Redirect(w, r, "/admin/?err="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/admin/#features", http.StatusSeeOther)
}

func (s *Server) featureIntentStatusPOST(w http.ResponseWriter, r *http.Request) {
	u := s.requireAdmin(w, r)
	if u == nil {
		return
	}
	if !canOffice(u) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := s.store.SetFeatureIntentStatus(r.Context(), id, r.FormValue("status")); err != nil {
		http.Redirect(w, r, "/admin/?err="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/admin/#features", http.StatusSeeOther)
}

func (s *Server) todayChatPOST(w http.ResponseWriter, r *http.Request) {
	u := s.requireAdmin(w, r)
	if u == nil {
		return
	}
	if !canOffice(u) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	company := readCompanySlug(r)
	text := strings.TrimSpace(r.FormValue("text"))
	if text == "" {
		http.Redirect(w, r, "/admin/#chat", http.StatusSeeOther)
		return
	}
	chatID := deskChatID(u.ID, company)
	in := opschat.Inbound{
		ChatID: chatID,
		FromID: strings.TrimSpace(u.TelegramID),
		Text:   text,
	}
	if in.FromID == "" {
		in.FromID = "desk-" + strconv.FormatInt(u.ID, 10)
	}
	// Desk companion reuses the ops turn, but LookupUserByTelegram needs a real id.
	// Prefer Telegram id; otherwise append locally without department call.
	if strings.TrimSpace(u.TelegramID) == "" {
		_ = s.store.AppendOpsChat(r.Context(), chatID, "you", text)
		_ = s.store.AppendOpsChat(r.Context(), chatID, "assistant", "Paste your Telegram id on People so this chat can run the same clerks as ops Telegram. Until then, use the queue stamps above.")
		http.Redirect(w, r, "/admin/#chat", http.StatusSeeOther)
		return
	}
	reply, err := s.opsTurn(r.Context(), in)
	if err != nil || strings.TrimSpace(reply) == "" {
		if err != nil {
			reply = "The worker did not answer. Try again, or open Tools for the desk you need."
		}
	}
	_ = reply // opsTurn already appended the assistant line
	http.Redirect(w, r, "/admin/#chat", http.StatusSeeOther)
}
