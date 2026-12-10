package admin

import (
	"testing"
	"time"
)

func TestDefaultCompanyForProject(t *testing.T) {
	if defaultCompanyForProject("momlaunchpad") != companyIGetBelle {
		t.Fatal("momlaunchpad belongs on IGetBelle")
	}
	if defaultCompanyForProject("academy") != companyTMP {
		t.Fatal("academy belongs on TMP")
	}
}

func TestBuildTodayCardsOrder(t *testing.T) {
	co := companyBySlug(companyTMP)
	projects := []Project{{ID: 1, Name: "Academy", Slug: "academy", Stage: "selling", CompanySlug: companyTMP}}
	jobs := []DeskJob{{ID: 9, Desk: "delivery", Title: "Plan week", Status: "proposed", Summary: "Accept the plan"}}
	events := []ProjectEvent{{
		ID: 3, ProjectID: 1, ProjectName: "Academy", Title: "Unilag class",
		Kind: "training", StartsOn: time.Now().Add(24 * time.Hour), Status: "planned",
	}}
	intents := []FeatureIntent{{ID: 2, Name: "Forum host", Description: "IGetBelle community", Status: "wanted"}}
	cards := buildTodayCards(co, projects, events, nil, jobs, nil, intents, nil, nil)
	if len(cards) < 3 {
		t.Fatalf("cards %d", len(cards))
	}
	if cards[0].Kind != "decide" {
		t.Fatalf("first should be decide, got %s", cards[0].Kind)
	}
	if cards[0].AcceptHref == "" {
		t.Fatal("decide card needs Accept")
	}
}

func TestParseTodayRank(t *testing.T) {
	cards := []TodayCard{
		{ID: "a", Title: "A", Priority: 10},
		{ID: "b", Title: "B", Priority: 20},
		{ID: "c", Title: "C", Priority: 30},
	}
	got := parseTodayRank(`["c","a","b"]`, cards)
	if len(got) != 3 || got[0].ID != "c" || got[1].ID != "a" {
		t.Fatalf("%+v", got)
	}
	if parseTodayRank("nope", cards) != nil {
		t.Fatal("bad json")
	}
}

func TestCleanFeatureIntent(t *testing.T) {
	if _, err := cleanFeatureIntent("", "x", "wanted"); err == nil {
		t.Fatal("name required")
	}
	f, err := cleanFeatureIntent(" Forum host ", " Host on internal forum ", "")
	if err != nil || f.Status != "wanted" || f.Name != "Forum host" {
		t.Fatalf("%+v %v", f, err)
	}
}

func TestDeskChatID(t *testing.T) {
	if deskChatID(7, "IGetBelle") != "desk:7:igetbelle" {
		t.Fatal(deskChatID(7, "IGetBelle"))
	}
}
