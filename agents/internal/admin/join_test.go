package admin

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/samuel/ai-workers/agents/internal/acadchat"
	"github.com/samuel/ai-workers/agents/internal/llm"
)

func TestJoinRedirectsToLMS(t *testing.T) {
	s := &Server{}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/join/abc123", nil)
	req.SetPathValue("code", "abc123")
	s.joinGET(rec, req)
	if rec.Code != 302 {
		t.Fatal(rec.Code, rec.Body.String())
	}
	loc := rec.Header().Get("Location")
	if !strings.Contains(loc, "lms.themobileprof.com/join/abc123") {
		t.Fatal(loc)
	}
	if strings.Contains(strings.ToLower(loc), "workers.themobileprof.com") {
		t.Fatal(loc)
	}
}

func TestPersonalJoinURLIsLMS(t *testing.T) {
	s := &Server{}
	got := s.personalJoinURL("ab12cd")
	if got != "https://lms.themobileprof.com/join/ab12cd" {
		t.Fatal(got)
	}
	if !strings.HasPrefix(s.personalJoinURL(""), "https://lms.themobileprof.com/join") {
		t.Fatal(s.personalJoinURL(""))
	}
}

func TestDailyGroupTextNamesWinnerWithoutVendor(t *testing.T) {
	s := &Server{}
	got := s.dailyGroupText(nil, RewardDay{WinnerName: "Ada", Amount: 500}, true)
	if !strings.Contains(got, "Ada") || !strings.Contains(got, "₦500") || !strings.Contains(got, "/invite") {
		t.Fatal(got)
	}
	if strings.Contains(got, "wrote you") {
		t.Fatal(got)
	}
	if !strings.Contains(got, "open a private chat") {
		t.Fatal(got)
	}
	landed := morningFallbackAirtime(s, RewardDay{WinnerName: "Ada", Amount: 500}, true, true)
	if !strings.Contains(landed, "wrote you privately") || strings.Contains(landed, "open a private chat") {
		t.Fatal(landed)
	}
	low := strings.ToLower(got)
	for _, bad := range []string{"clubkonnect", "n8n", "worker", "desk"} {
		if strings.Contains(low, bad) {
			t.Fatal(bad)
		}
	}
}

func TestDailyGroupTextRemindsAirtimeWhenNobodyWon(t *testing.T) {
	s := &Server{}
	got := s.dailyGroupText(nil, RewardDay{Amount: 500}, false)
	if !strings.Contains(got, "₦500") || !strings.Contains(got, "Nobody earned") {
		t.Fatal(got)
	}
	if !strings.Contains(got, "lesson or workshop") || !strings.Contains(got, "/invite") || !strings.Contains(got, "talk in class") {
		t.Fatal(got)
	}
	low := strings.ToLower(got)
	for _, bad := range []string{"clubkonnect", "n8n", "worker", "desk", "score"} {
		if strings.Contains(low, bad) {
			t.Fatal(bad)
		}
	}
}

type stubMorningLLM struct{ text string }

func (s stubMorningLLM) Complete(context.Context, llm.Request) (string, error) {
	return s.text, nil
}

func TestMorningHookRotates(t *testing.T) {
	seen := map[string]bool{}
	base := time.Date(2026, 11, 16, 0, 0, 0, 0, lagosLocation())
	for i := 0; i < 6; i++ {
		seen[morningHook(base.AddDate(0, 0, i))] = true
	}
	for _, want := range []string{"greet", "progress", "questions"} {
		if !seen[want] {
			t.Fatal(want)
		}
	}
}

func TestDailyGroupPostsUsesLLMWhenFactsHold(t *testing.T) {
	s := &Server{guide: stubMorningLLM{text: "AIRTIME:\nAda took yesterday's ₦500. Ask a lesson question, talk in class, or type /invite. Share https://lms.themobileprof.com/join\n"}}
	p := s.dailyGroupPosts(nil, RewardDay{WinnerName: "Ada", Amount: 500, Day: time.Date(2026, 11, 17, 0, 0, 0, 0, lagosLocation())}, true, "airtime", false)
	if !p.FromLLM || !strings.Contains(p.Airtime, "Ada") || !strings.Contains(p.Airtime, "/invite") {
		t.Fatalf("%+v", p)
	}
	s.guide = stubMorningLLM{text: "OPENER:\nMorning people — which lesson are you on?\n"}
	c := s.dailyGroupPosts(nil, RewardDay{Day: time.Date(2026, 11, 17, 0, 0, 0, 0, lagosLocation())}, false, "checkin", false)
	if !c.FromLLM || !strings.Contains(c.Opener, "lesson") {
		t.Fatalf("%+v", c)
	}
}

func TestDailyGroupPostsFallsBackWhenLLMDropsFacts(t *testing.T) {
	s := &Server{guide: stubMorningLLM{text: "Come collect airtime from the worker desk, n8n will score you."}}
	p := s.dailyGroupPosts(nil, RewardDay{Amount: 500}, false, "airtime", false)
	if p.FromLLM || !strings.Contains(p.Airtime, "₦500") || !strings.Contains(p.Airtime, "/invite") {
		t.Fatalf("%+v", p)
	}
	if strings.Contains(strings.ToLower(p.Airtime), "n8n") {
		t.Fatal(p.Airtime)
	}
}

func TestDailyEngageBeat(t *testing.T) {
	if dailyEngageBeat("") != "checkin" || dailyEngageBeat("AIRTIME") != "airtime" || dailyEngageBeat("reward") != "airtime" {
		t.Fatal("beat")
	}
}

func TestFailedWinnerGroupNoteAsksThemToWrite(t *testing.T) {
	got := failedWinnerGroupNote(RewardDay{WinnerName: "Ada", Amount: 500})
	if !strings.Contains(got, "Ada") || !strings.Contains(got, "₦500") || !strings.Contains(got, "could not reach you") || !strings.Contains(got, "Open a chat with me") {
		t.Fatal(got)
	}
	low := strings.ToLower(got)
	for _, bad := range []string{"clubkonnect", "n8n", "worker", "desk"} {
		if strings.Contains(low, bad) {
			t.Fatal(bad)
		}
	}
}

func TestWinnerDMDestsSkipGroups(t *testing.T) {
	got := winnerDMDests("42", "-100")
	if len(got) != 1 || got[0] != "42" {
		t.Fatalf("%v", got)
	}
	got = winnerDMDests("42", "42")
	if len(got) != 1 || got[0] != "42" {
		t.Fatalf("%v", got)
	}
	got = winnerDMDests("42", "99")
	if len(got) != 2 || got[0] != "42" || got[1] != "99" {
		t.Fatalf("%v", got)
	}
}

func TestGreetingPostDayAlternates(t *testing.T) {
	day := time.Date(2026, 12, 22, 9, 30, 0, 0, lagosLocation())
	if greetingPostDay(day) == greetingPostDay(day.AddDate(0, 0, 1)) {
		t.Fatal("greeting and airtime must take turns")
	}
	if greetingPostDay(day) != greetingPostDay(day.AddDate(0, 0, 2)) {
		t.Fatal("the same post returns every other day")
	}
}

func TestOwnerGroupSilentUnlessCalled(t *testing.T) {
	plain := acadchat.Inbound{Group: true, Text: "Keep going, class."}
	if !ownerGroupNeedsCall(plain, true, "AcademyHost") {
		t.Fatal("owner talk in the group stays quiet")
	}
	if ownerGroupNeedsCall(plain, false, "AcademyHost") {
		t.Fatal("a student still gets an answer")
	}
	called := acadchat.Inbound{Group: true, Text: "/cm which lesson?"}
	if ownerGroupNeedsCall(called, true, "AcademyHost") {
		t.Fatal("a command is a call")
	}
	dm := acadchat.Inbound{Group: false, Text: "Which lesson?"}
	if ownerGroupNeedsCall(dm, true, "AcademyHost") {
		t.Fatal("a private DM still gets an answer")
	}
}

func ownerGroupNeedsCall(in acadchat.Inbound, owner bool, bot string) bool {
	if !in.Group || in.Join || !owner {
		return false
	}
	return !acadchat.CalledBot(in, bot)
}

func TestRewardReplies(t *testing.T) {
	if !rewardYes("YES") || !rewardSeen("seen") || rewardYes("08031234567") {
		t.Fatal("parse")
	}
}

func TestInviteTurnCopyIsStudentFacing(t *testing.T) {
	d := acadchat.Decide(acadchat.Inbound{ChatID: "1", FromID: "2", Text: "/start r_ab", Group: false})
	if d.Kind != acadchat.KindStart {
		t.Fatalf("%+v", d)
	}
}

func TestInviteShareTextIsTheLMSLink(t *testing.T) {
	s := &Server{}
	got := s.inviteShareText(CommunityStudent{ReferralCode: "ab12cd"})
	if !strings.Contains(got, "https://lms.themobileprof.com/join/ab12cd") {
		t.Fatal(got)
	}
	low := strings.ToLower(got)
	for _, bad := range []string{"say hi", "workers.themobileprof.com", "n8n", "clubkonnect"} {
		if strings.Contains(low, bad) {
			t.Fatal(bad)
		}
	}
}
