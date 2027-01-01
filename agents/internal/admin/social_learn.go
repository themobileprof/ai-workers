package admin

import (
	"strings"

	"github.com/samuel/ai-workers/agents/internal/departments/social"
)

// SocialBrief is what the next draft and Grok read before writing.
type SocialBrief struct {
	Project       Project        `json:"project"`
	TargetMarket  string         `json:"target_market"`
	CRMCells      []string       `json:"crm_cells"`
	NextType      string         `json:"next_content_type"`
	LikedTypes    []string       `json:"liked_types"`
	DislikedTypes []string       `json:"disliked_types"`
	Lessons       []string       `json:"lessons"`
	Recent        []SocialPost   `json:"recent"`
	TypeScores    map[string]int `json:"type_scores"`
}

func scoreContentTypes(posts []SocialPost) map[string]int {
	scores := map[string]int{}
	for _, t := range social.ContentTypes() {
		scores[t] = 0
	}
	for _, p := range posts {
		t := social.NormalizeType(p.ContentType)
		if t == "" {
			continue
		}
		if p.Rank >= 4 {
			scores[t] += p.Rank - 3
		}
		if p.Rank > 0 && p.Rank <= 2 {
			scores[t] -= 3 - p.Rank + 1
		}
	}
	return scores
}

func likedAndDisliked(scores map[string]int) (liked, disliked []string) {
	for _, t := range social.ContentTypes() {
		if scores[t] > 0 {
			liked = append(liked, t)
		}
		if scores[t] < 0 {
			disliked = append(disliked, t)
		}
	}
	return liked, disliked
}

// NextContentType prefers an unused type, then the highest score, and skips a type that just ran.
func NextContentType(posts []SocialPost, scores map[string]int) string {
	used := map[string]int{}
	last := ""
	for i, p := range posts {
		t := social.NormalizeType(p.ContentType)
		if t == "" {
			continue
		}
		used[t]++
		if i == 0 {
			last = t
		}
	}
	best := ""
	bestScore := -999
	for _, t := range social.ContentTypes() {
		if t == last && len(social.ContentTypes()) > 1 {
			continue
		}
		score := scores[t]
		if used[t] == 0 {
			score += 2
		}
		if score > bestScore {
			bestScore = score
			best = t
		}
	}
	if best == "" {
		return "story"
	}
	return best
}

func crmCellsForProject(contacts []CRMContact, projectID int64) []string {
	seen := map[string]bool{}
	var out []string
	for _, c := range contacts {
		if projectID > 0 && c.ProjectID != 0 && c.ProjectID != projectID {
			continue
		}
		for _, line := range strings.Split(c.Notes, "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(strings.ToLower(line), "cell:") {
				continue
			}
			if seen[line] {
				continue
			}
			seen[line] = true
			out = append(out, line)
			if len(out) == 8 {
				return out
			}
		}
	}
	return out
}

func targetMarketFrom(p Project, cells []string) string {
	if s := strings.TrimSpace(p.TrafficCells); s != "" {
		return s
	}
	if len(cells) > 0 {
		return cells[0]
	}
	if s := strings.TrimSpace(p.Hypothesis); s != "" {
		return s
	}
	return strings.TrimSpace(p.OneLiner)
}

func socialLessonLines(lessons []SocialLesson) []string {
	var out []string
	for _, l := range lessons {
		if s := strings.TrimSpace(l.Lesson); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func pickSocialProject(projects []Project, company string, projectID int64, slug string) (Project, bool) {
	return pickSocialProjectRotated(projects, company, projectID, slug, nil)
}

func pickSocialProjectRotated(projects []Project, company string, projectID int64, slug string, lastPost map[int64]int64) (Project, bool) {
	company = normalizeSlug(company)
	slug = normalizeSlug(slug)
	var fallback Project
	var haveFallback bool
	for _, p := range projects {
		if company != "" && normalizeSlug(p.CompanySlug) != company {
			continue
		}
		if p.Stage == "parked" || p.Stage == "killed" {
			continue
		}
		if projectID > 0 && p.ID == projectID {
			return p, true
		}
		if slug != "" && p.Slug == slug {
			return p, true
		}
		if strings.TrimSpace(p.OneLiner) == "" {
			continue
		}
		if !haveFallback {
			fallback, haveFallback = p, true
			continue
		}
		if lastPost != nil {
			if lastPost[p.ID] < lastPost[fallback.ID] {
				fallback = p
				continue
			}
			if lastPost[p.ID] > lastPost[fallback.ID] {
				continue
			}
		}
		if stageRank(p.Stage) < stageRank(fallback.Stage) {
			fallback = p
		}
	}
	if projectID > 0 || slug != "" {
		return Project{}, false
	}
	return fallback, haveFallback
}

func stageRank(stage string) int {
	switch stage {
	case "selling":
		return 0
	case "testing":
		return 1
	case "fundable":
		return 2
	case "idea":
		return 3
	default:
		return 4
	}
}

func feedbackLesson(p SocialPost) string {
	kind := social.NormalizeType(p.ContentType)
	if kind == "" {
		kind = "post"
	}
	market := strings.TrimSpace(p.TargetMarket)
	who := "this audience"
	if market != "" {
		who = market
	}
	switch {
	case p.Rank >= 4:
		return "The owner ranked a " + kind + " post highly for " + who + ". Write more of that type for the same market."
	case p.Rank > 0 && p.Rank <= 2:
		return "The owner ranked a " + kind + " post poorly for " + who + ". Try a different content type next."
	default:
		return ""
	}
}
