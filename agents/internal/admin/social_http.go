package admin

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/samuel/ai-workers/agents/internal/contract"
	"github.com/samuel/ai-workers/agents/internal/departments/social"
	"github.com/samuel/ai-workers/agents/internal/llm"
)

func (s *Server) WithImageGen(g llm.ImageGenerator) {
	if s != nil {
		s.imageGen = g
	}
}

func (s *Server) requireSocial(w http.ResponseWriter, r *http.Request) *User {
	u := s.requireAdmin(w, r)
	if u == nil {
		return nil
	}
	if canOffice(u) || Handles(*u, "social") {
		return u
	}
	http.Error(w, "not assigned to this desk", http.StatusForbidden)
	return nil
}

func socialFlash(ok string) string {
	switch ok {
	case "drafted":
		return "The next post is on this book. Grok Bot posts it on the granted account, then files the live URL here. Rank it after it is live."
	case "posted":
		return "Marked as posted. Rank it so the next draft can learn."
	case "feedback":
		return "Feedback saved. The next draft reads this rank."
	case "retired":
		return "Retired. It will not be posted."
	default:
		return ""
	}
}

func (s *Server) socialGET(w http.ResponseWriter, r *http.Request) {
	u := s.requireSocial(w, r)
	if u == nil {
		return
	}
	s.render(w, "social", s.socialView(r, u, "", socialFlash(r.URL.Query().Get("ok"))))
}

func (s *Server) socialView(r *http.Request, u *User, errMsg, flash string) pageData {
	company := readCompanySlug(r)
	posts, err := s.store.ListSocialPosts(r.Context(), company, 80)
	projects, _ := s.store.ListProjectsForCompany(r.Context(), company)
	lessons, _ := s.store.ListSocialLessons(r.Context(), 0, 8)
	data := pageData{
		Title:         "Social",
		Nav:           "social",
		User:          u,
		Projects:      projects,
		SocialPosts:   posts,
		SocialLessons: lessons,
		Flash:         flash,
		Error:         errMsg,
		CanSocial:     true,
	}
	if err != nil && data.Error == "" {
		data.Error = err.Error()
	}
	return data
}

func (s *Server) socialGeneratePOST(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(w, r) {
		return
	}
	u := s.requireSocial(w, r)
	if u == nil {
		return
	}
	_ = r.ParseForm()
	pid, _ := strconv.ParseInt(r.FormValue("project_id"), 10, 64)
	post, err := s.runSocialCycle(r.Context(), readCompanySlug(r), pid, r.FormValue("project_slug"), r.FormValue("platform"), "desk:"+u.Name)
	if err != nil {
		s.render(w, "social", s.socialView(r, u, err.Error(), ""))
		return
	}
	http.Redirect(w, r, "/admin/social?ok=drafted#post-"+strconv.FormatInt(post.ID, 10), http.StatusSeeOther)
}

func (s *Server) socialImageGET(w http.ResponseWriter, r *http.Request) {
	u := s.requireSocial(w, r)
	if u == nil {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	mime, data, err := s.store.SocialPostImage(r.Context(), id)
	if err != nil || len(data) == 0 {
		http.NotFound(w, r)
		return
	}
	if mime == "" {
		mime = "image/png"
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Cache-Control", "private, max-age=120")
	_, _ = w.Write(data)
}

func (s *Server) socialRankPOST(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(w, r) {
		return
	}
	u := s.requireSocial(w, r)
	if u == nil {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	_ = r.ParseForm()
	note := r.FormValue("note")
	rank, _ := strconv.Atoi(r.FormValue("rank"))
	if err := s.store.SetSocialRank(r.Context(), id, u.ID, rank, note); err != nil {
		s.render(w, "social", s.socialView(r, u, err.Error(), ""))
		return
	}
	if post, err := s.store.GetSocialPost(r.Context(), id); err == nil {
		_ = s.store.InsertSocialLesson(r.Context(), SocialLesson{
			ProjectID:    post.ProjectID,
			ContentType:  post.ContentType,
			TargetMarket: post.TargetMarket,
			Lesson:       feedbackLesson(post),
			SourcePostID: post.ID,
		})
	}
	http.Redirect(w, r, "/admin/social?ok=feedback#post-"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

func (s *Server) socialPostedPOST(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(w, r) {
		return
	}
	u := s.requireSocial(w, r)
	if u == nil {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	_ = r.ParseForm()
	if err := s.store.MarkSocialPosted(r.Context(), id, r.FormValue("posted_url")); err != nil {
		s.render(w, "social", s.socialView(r, u, err.Error(), ""))
		return
	}
	http.Redirect(w, r, "/admin/social?ok=posted#post-"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

func (s *Server) socialRetirePOST(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(w, r) {
		return
	}
	u := s.requireSocial(w, r)
	if u == nil {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := s.store.RetireSocialPost(r.Context(), id); err != nil {
		s.render(w, "social", s.socialView(r, u, err.Error(), ""))
		return
	}
	http.Redirect(w, r, "/admin/social?ok=retired", http.StatusSeeOther)
}

func (s *Server) EnrichSocial(ctx context.Context, req contract.Request) contract.Request {
	if s == nil || s.store == nil {
		return req
	}
	data := contract.ContextObject(req.ContextData)
	brief, err := s.buildSocialBrief(ctx, strVal(data["company_slug"]), int64Val(data["project_id"]), firstNonEmpty(strVal(data["project_slug"]), strVal(data["project"])), req.TaskDescription)
	if err != nil {
		return req
	}
	s.attachSocialBrief(data, brief)
	data["cannot_send"] = true
	raw, _ := json.Marshal(data)
	req.ContextData = raw
	return req
}

func (s *Server) applySocialResponse(ctx context.Context, req contract.Request, resp contract.Response) {
	if s == nil || s.store == nil || resp.Status != contract.StatusSuccess {
		return
	}
	sd := resp.StructuredData
	if sd == nil {
		return
	}
	if strings.EqualFold(strVal(sd["task_type"]), "learn") {
		return
	}
	body := firstNonEmpty(strVal(sd["body"]), strVal(sd["copy"]))
	if body == "" {
		return
	}
	data := contract.ContextObject(req.ContextData)
	if int64Val(sd["social_post_id"]) > 0 {
		return
	}
	post, err := s.fileSocialDraft(ctx, data, sd, "worker")
	if err != nil {
		return
	}
	sd["social_post_id"] = post.ID
	sd["save_post"] = true
}

func (s *Server) runSocialCycle(ctx context.Context, company string, projectID int64, slug, platform, createdBy string) (SocialPost, error) {
	fn := s.workers["social"]
	if fn == nil {
		return SocialPost{}, errStringError("Social worker is not wired on this process")
	}
	brief, err := s.buildSocialBrief(ctx, company, projectID, slug, "")
	if err != nil {
		return SocialPost{}, err
	}
	data := map[string]any{
		"channel":      "cycle",
		"department":   "social",
		"company_slug": company,
		"cannot_send":  true,
	}
	s.attachSocialBrief(data, brief)
	if platform != "" {
		data["platform"] = social.NormalizePlatform(platform)
	}
	raw, _ := json.Marshal(data)
	task := "Draft the next organic post for " + brief.Project.Name + ". Use content type " + brief.NextType + ". Learn from the feedback on the Social book."
	if platform != "" {
		task += " Platform: " + social.NormalizePlatform(platform) + "."
	}
	resp, err := fn(ctx, contract.Request{TaskDescription: task, ContextData: raw})
	if err != nil {
		return SocialPost{}, err
	}
	if resp.Status != contract.StatusSuccess {
		msg := resp.OutputText
		if msg == "" {
			msg = "Social worker did not draft a post"
		}
		return SocialPost{}, errStringError(msg)
	}
	return s.fileSocialDraft(ctx, data, resp.StructuredData, createdBy)
}

func (s *Server) fileSocialDraft(ctx context.Context, data, sd map[string]any, createdBy string) (SocialPost, error) {
	if sd == nil {
		sd = map[string]any{}
	}
	projects, _ := s.store.ListProjects(ctx)
	p, ok := matchProject(projects, mergeMaps(data, sd), strVal(sd["body"]))
	if !ok {
		p, ok = pickSocialProject(projects, strVal(data["company_slug"]), int64Val(data["project_id"]), firstNonEmpty(strVal(sd["project_slug"]), strVal(data["project_slug"])))
	}
	company := strVal(data["company_slug"])
	if ok && company == "" {
		company = p.CompanySlug
	}
	if company == "" {
		company = companyTMP
	}
	body := firstNonEmpty(strVal(sd["body"]), strVal(sd["copy"]))
	post := SocialPost{
		CompanySlug:  company,
		Platform:     social.NormalizePlatform(firstNonEmpty(strVal(sd["platform"]), strVal(data["platform"]))),
		ContentType:  social.NormalizeType(firstNonEmpty(strVal(sd["content_type"]), strVal(data["next_content_type"]))),
		TargetMarket: firstNonEmpty(strVal(sd["target_market"]), strVal(data["target_market"])),
		Title:        strVal(sd["title"]),
		Body:         body,
		ImagePrompt:  strVal(sd["image_prompt"]),
		CreatedBy:    createdBy,
		Status:       "ready",
	}
	if ok {
		post.ProjectID = p.ID
		if post.TargetMarket == "" {
			post.TargetMarket = targetMarketFrom(p, nil)
		}
	}
	if post.ContentType == "" {
		post.ContentType = "story"
	}
	if post.Title == "" {
		post.Title = clipSocial(body, 80)
	}
	var image []byte
	if (boolVal(sd["image_needed"]) || post.ImagePrompt != "") && s.imageGen != nil && post.ImagePrompt != "" {
		aspect := "1:1"
		if post.Platform == "instagram" {
			aspect = "4:5"
		}
		if post.Platform == "linkedin" || post.Platform == "facebook" {
			aspect = "16:9"
		}
		img, err := s.imageGen.GenerateImage(ctx, post.ImagePrompt+" Do not invent a named real person's face, a metrics screenshot, or a logo that was not described.", aspect)
		if err == nil && len(img.Data) > 0 {
			image = img.Data
			post.ImageMIME = img.MIME
		}
	}
	saved, err := s.store.InsertSocialPost(ctx, post, image)
	if err != nil {
		return SocialPost{}, err
	}
	if lesson := strVal(sd["lesson"]); lesson != "" {
		_ = s.store.InsertSocialLesson(ctx, SocialLesson{
			ProjectID:    saved.ProjectID,
			ContentType:  saved.ContentType,
			TargetMarket: saved.TargetMarket,
			Lesson:       lesson,
			SourcePostID: saved.ID,
		})
	}
	return saved, nil
}

func (s *Server) buildSocialBrief(ctx context.Context, company string, projectID int64, slug, task string) (SocialBrief, error) {
	projects, err := s.store.ListProjects(ctx)
	if err != nil {
		return SocialBrief{}, err
	}
	p, ok := matchProject(projects, map[string]any{"project_id": projectID, "project_slug": slug}, task)
	if !ok {
		last := map[int64]int64{}
		if recent, err := s.store.ListSocialPosts(ctx, company, 80); err == nil {
			for _, post := range recent {
				if post.ProjectID == 0 {
					continue
				}
				ts := post.CreatedAt.Unix()
				if ts > last[post.ProjectID] {
					last[post.ProjectID] = ts
				}
			}
		}
		p, ok = pickSocialProjectRotated(projects, company, projectID, slug, last)
	}
	if !ok {
		return SocialBrief{}, errStringError("Name a project that has a one-liner on the Card.")
	}
	posts, _ := s.store.ListSocialPostsForProject(ctx, p.ID, 24)
	scores := scoreContentTypes(posts)
	liked, disliked := likedAndDisliked(scores)
	contacts, _ := s.store.ListCRMContacts(ctx)
	cells := crmCellsForProject(contacts, p.ID)
	lessons, _ := s.store.ListSocialLessons(ctx, p.ID, 8)
	return SocialBrief{
		Project:       p,
		TargetMarket:  targetMarketFrom(p, cells),
		CRMCells:      cells,
		NextType:      NextContentType(posts, scores),
		LikedTypes:    liked,
		DislikedTypes: disliked,
		Lessons:       socialLessonLines(lessons),
		Recent:        posts,
		TypeScores:    scores,
	}, nil
}

func (s *Server) attachSocialBrief(data map[string]any, brief SocialBrief) {
	attachProductProject(data, brief.Project)
	data["company_slug"] = brief.Project.CompanySlug
	data["target_market"] = brief.TargetMarket
	data["crm_cells"] = brief.CRMCells
	data["next_content_type"] = brief.NextType
	data["cells"] = brief.Project.TrafficCells
	recent := make([]map[string]any, 0, len(brief.Recent))
	for _, p := range brief.Recent {
		recent = append(recent, map[string]any{
			"id": p.ID, "platform": p.Platform, "content_type": p.ContentType,
			"status": p.Status, "rank": p.Rank, "title": p.Title,
		})
	}
	data["feedback"] = map[string]any{
		"liked_types":    brief.LikedTypes,
		"disliked_types": brief.DislikedTypes,
		"lessons":        brief.Lessons,
		"type_scores":    brief.TypeScores,
		"recent":         recent,
	}
}

func (s *Server) internalSocialBriefGET(w http.ResponseWriter, r *http.Request) {
	if !s.internalOK(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	pid, _ := strconv.ParseInt(r.URL.Query().Get("project_id"), 10, 64)
	brief, err := s.buildSocialBrief(r.Context(), r.URL.Query().Get("company"), pid, r.URL.Query().Get("project"), "")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, brief)
}

func (s *Server) internalSocialPostsGET(w http.ResponseWriter, r *http.Request) {
	if !s.internalOK(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	posts, err := s.store.ListSocialPosts(r.Context(), r.URL.Query().Get("company"), 40)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, posts)
}

func (s *Server) internalSocialCyclePOST(w http.ResponseWriter, r *http.Request) {
	if !s.internalOK(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	if body == nil {
		body = map[string]any{}
	}
	company := firstNonEmpty(firstNonEmpty(strVal(body["company"]), r.URL.Query().Get("company")), companyTMP)
	post, err := s.runSocialCycle(r.Context(), company, int64Val(body["project_id"]), strVal(body["project_slug"]), strVal(body["platform"]), "cycle")
	if err != nil {
		writeJSON(w, map[string]any{"status": "failed", "error": err.Error()})
		return
	}
	writeJSON(w, s.socialPostPayload(r.Context(), post))
}

func (s *Server) internalSocialPostedPOST(w http.ResponseWriter, r *http.Request) {
	if !s.internalOK(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	url := ""
	if body != nil {
		url = strVal(body["posted_url"])
	}
	if err := s.store.MarkSocialPosted(r.Context(), id, url); err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	post, _ := s.store.GetSocialPost(r.Context(), id)
	writeJSON(w, post)
}

func (s *Server) socialPostPayload(ctx context.Context, post SocialPost) map[string]any {
	out := map[string]any{
		"status":        "success",
		"id":            post.ID,
		"project_id":    post.ProjectID,
		"project_slug":  post.ProjectSlug,
		"platform":      post.Platform,
		"content_type":  post.ContentType,
		"target_market": post.TargetMarket,
		"title":         post.Title,
		"body":          post.Body,
		"image_prompt":  post.ImagePrompt,
		"post_status":   post.Status,
		"posted_url":    post.PostedURL,
		"desk":          "https://workers.themobileprof.com/admin/social",
	}
	if post.HasImage {
		mime, data, err := s.store.SocialPostImage(ctx, post.ID)
		if err == nil && len(data) > 0 {
			out["image_mime"] = mime
			out["image_base64"] = base64.StdEncoding.EncodeToString(data)
		}
	}
	return out
}

type stringError string

func (e stringError) Error() string { return string(e) }

func errStringError(s string) error { return stringError(s) }

func mergeMaps(a, b map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		if _, exists := out[k]; !exists || strVal(out[k]) == "" {
			out[k] = v
		}
	}
	return out
}

func clipSocial(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return strings.TrimSpace(s[:n])
}
