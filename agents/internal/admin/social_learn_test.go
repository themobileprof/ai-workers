package admin

import (
	"strings"
	"testing"
)

func TestNextContentTypeExploresThenFollowsLikes(t *testing.T) {
	posts := []SocialPost{
		{ContentType: "story", Rank: 5},
		{ContentType: "offer", Rank: 1},
	}
	scores := scoreContentTypes(posts)
	if scores["story"] <= 0 || scores["offer"] >= 0 {
		t.Fatalf("scores %+v", scores)
	}
	next := NextContentType(posts, scores)
	if next == "story" || next == "offer" {
		t.Fatalf("should explore a fresh type, got %s", next)
	}
	liked, disliked := likedAndDisliked(scores)
	if len(liked) != 1 || liked[0] != "story" {
		t.Fatalf("liked %v", liked)
	}
	if len(disliked) != 1 || disliked[0] != "offer" {
		t.Fatalf("disliked %v", disliked)
	}
}

func TestPickSocialProjectSkipsKilled(t *testing.T) {
	projects := []Project{
		{ID: 1, Slug: "dead", CompanySlug: "tmp", Stage: "killed", OneLiner: "gone"},
		{ID: 2, Slug: "homegauge", CompanySlug: "tmp", Stage: "testing", OneLiner: "gauge"},
	}
	got, ok := pickSocialProject(projects, "tmp", 0, "")
	if !ok || got.Slug != "homegauge" {
		t.Fatalf("got %+v %v", got, ok)
	}
}

func TestCRMCellsReadsNamedLines(t *testing.T) {
	cells := crmCellsForProject([]CRMContact{
		{ProjectID: 2, Notes: "hello\nCell: Ikeja × mechanic × books"},
	}, 2)
	if len(cells) != 1 {
		t.Fatalf("cells %v", cells)
	}
}

func TestFeedbackLessonNamesTheType(t *testing.T) {
	up := feedbackLesson(SocialPost{ContentType: "story", TargetMarket: "workshop owners", Rank: 5})
	if up == "" || !containsAll(up, "story", "workshop owners") {
		t.Fatalf("up %s", up)
	}
	down := feedbackLesson(SocialPost{ContentType: "offer", Rank: 1})
	if down == "" {
		t.Fatal("down")
	}
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !strings.Contains(s, p) {
			return false
		}
	}
	return true
}
