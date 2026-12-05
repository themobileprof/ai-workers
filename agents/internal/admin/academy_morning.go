package admin

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/samuel/ai-workers/agents/internal/llm"
)

type dailyMorningPosts struct {
	Hook    string
	Opener  string
	Airtime string
	FromLLM bool
}

func (s *Server) dailyGroupPosts(ctx context.Context, rd RewardDay, has bool, beat string, reached bool) dailyMorningPosts {
	beat = dailyEngageBeat(beat)
	hook := morningHook(rd.Day)
	fallback := dailyMorningPosts{
		Hook:    hook,
		Opener:  morningFallbackOpener(hook),
		Airtime: morningFallbackAirtime(s, rd, has, reached),
	}
	if s == nil || s.guide == nil {
		return fallback
	}
	if ctx == nil {
		ctx = context.Background()
	}
	llmCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	raw, err := s.guide.Complete(llmCtx, llm.Request{
		System: morningHostSystem(beat),
		Messages: []llm.Message{{
			Role:    "user",
			Content: morningHostUser(s, rd, has, hook, beat, reached),
		}},
		Plain: true,
	})
	if err != nil {
		log.Printf("academy morning llm: %v", err)
		return fallback
	}
	opener, airtime := parseMorningLLM(raw)
	if beat == "checkin" {
		if opener == "" {
			opener = strings.TrimSpace(raw)
		}
		if morningOpenerOK(opener, hook) {
			fallback.Opener = opener
			fallback.FromLLM = true
		}
		return fallback
	}
	if airtime == "" {
		airtime = strings.TrimSpace(raw)
	}
	if morningAirtimeOK(airtime, rd, has) && airtimeReachOK(airtime, has, reached) {
		fallback.Airtime = airtime
		fallback.FromLLM = true
	}
	return fallback
}

func (s *Server) dailyGroupText(ctx context.Context, rd RewardDay, has bool) string {
	p := s.dailyGroupPosts(ctx, rd, has, "airtime", false)
	c := s.dailyGroupPosts(ctx, rd, has, "checkin", false)
	return strings.TrimSpace(c.Opener + "\n\n" + p.Airtime)
}

func morningHook(d time.Time) string {
	if d.IsZero() {
		d = time.Now().In(lagosLocation())
	}
	day := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, lagosLocation())
	switch (day.Unix() / 86400) % 3 {
	case 0:
		return "greet"
	case 1:
		return "progress"
	default:
		return "questions"
	}
}

func morningFallbackOpener(hook string) string {
	switch hook {
	case "progress":
		return "Morning class. Where is everyone right now — which course, and which lesson?"
	case "questions":
		return "Morning class. Stuck on a course, lesson, workshop, or quiz? Ask here. I will talk it through."
	default:
		return "Morning class. Hope the day is treating you kind — drop a hello if you are around."
	}
}

func morningFallbackAirtime(_ *Server, rd RewardDay, has, reached bool) string {
	naira := morningNaira(rd)
	how := "Ask a lesson or workshop question, talk in class, or type /invite."
	var b strings.Builder
	if has {
		b.WriteString("Yesterday ")
		b.WriteString(rd.WinnerName)
		b.WriteString(" showed up most. ")
		b.WriteString(rd.WinnerName)
		if reached {
			b.WriteString(", I wrote you privately for the ")
			b.WriteString(naira)
			b.WriteString(" airtime.")
		} else {
			b.WriteString(", open a private chat with me and say hello so I can send the ")
			b.WriteString(naira)
			b.WriteString(" airtime.")
		}
		b.WriteString("\n\nEveryone else: ")
		b.WriteString(naira)
		b.WriteString(" is still on tomorrow. ")
		b.WriteString(how)
	} else {
		b.WriteString("I have ")
		b.WriteString(naira)
		b.WriteString(" airtime to give out. Nobody earned yesterday's card — it is still here today. ")
		b.WriteString(how)
		b.WriteString(" The person who shows up most today gets ")
		b.WriteString(naira)
		b.WriteString(" tomorrow morning.")
	}
	return b.String()
}

func morningNaira(rd RewardDay) string {
	if rd.Amount <= 0 {
		return "₦500"
	}
	return fmt.Sprintf("₦%d", rd.Amount)
}

func morningHostSystem(beat string) string {
	base := `You are the Academy host in a student Telegram class for TheMobileProf Academy (Lagos).
Write one short phone message. Nigerian/West African conversational English is fine. Warm. No markdown headings, no hashtags, no bullet emoji spam.
Students must never hear about other bots, workers, desks, ops, n8n, books, legal, HR, vendors, ranking, or scores.
Do not invent an airtime amount, a winner, a URL, or a fourth way to earn. Do not explain how the winner is picked. Do not ask for phone numbers in the group.
`
	if beat == "airtime" {
		return base + "This message is the airtime note only — not a greeting. Output exactly:\nAIRTIME:\n(the message)"
	}
	return base + "This message is a check-in only — no airtime, no naira, no winner. Output exactly:\nOPENER:\n(the message)"
}

func morningHostUser(_ *Server, rd RewardDay, has bool, hook, beat string, reached bool) string {
	naira := morningNaira(rd)
	weekday := time.Now().In(lagosLocation()).Weekday().String()
	var b strings.Builder
	b.WriteString("Today is ")
	b.WriteString(weekday)
	b.WriteString(". Word this differently from a stiff memo.\n\n")
	if beat != "airtime" {
		b.WriteString("CHECK-IN hook (use only this one): ")
		switch hook {
		case "progress":
			b.WriteString("progress — Ask which course and which lesson people are on right now. One question. Invite a short reply in the group.\n")
		case "questions":
			b.WriteString("questions — Invite anyone stuck on a course, lesson, workshop, or quiz to ask here. You will talk it through. Do not dump a lesson.\n")
		default:
			b.WriteString("greet — A short fun Lagos morning greeting, then invite the room to talk. Not a joke about money or airtime.\n")
		}
		return b.String()
	}
	b.WriteString("AIRTIME facts you must include, reworded:\n")
	b.WriteString("- Amount (exact): ")
	b.WriteString(naira)
	b.WriteString(" airtime\n")
	if has {
		b.WriteString("- Winner: ")
		b.WriteString(rd.WinnerName)
		b.WriteString(" showed up most yesterday. ")
		if reached {
			b.WriteString("You already wrote them privately. Say that once. Do not ask them to open a chat or to message you.\n")
		} else {
			b.WriteString("The private note did not go through. Do not say you already wrote them. In this same message, ask them to open a private chat with you and say hello so you can send the airtime.\n")
		}
		b.WriteString("Tell everyone else ")
		b.WriteString(naira)
		b.WriteString(" is still on tomorrow.\n")
	} else {
		b.WriteString("- Nobody earned yesterday. The card is still here today. The person who shows up most today gets it tomorrow morning.\n")
	}
	b.WriteString("- Eligibility, one short sentence, not a numbered list: a lesson or workshop question, talking in class, or /invite. Do not paste a join URL.\n")
	return b.String()
}

func parseMorningLLM(raw string) (opener, airtime string) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)
	low := strings.ToLower(raw)
	i := strings.Index(low, "opener:")
	j := strings.Index(low, "airtime:")
	if i >= 0 && j > i {
		opener = strings.TrimSpace(raw[i+len("opener:") : j])
		airtime = strings.TrimSpace(raw[j+len("airtime:"):])
		return opener, airtime
	}
	if j >= 0 {
		return "", strings.TrimSpace(raw[j+len("airtime:"):])
	}
	if i >= 0 {
		return strings.TrimSpace(raw[i+len("opener:"):]), ""
	}
	return "", raw
}

func morningOpenerOK(s, hook string) bool {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 1200 || !studentFacingMorningOK(s) {
		return false
	}
	low := strings.ToLower(s)
	switch hook {
	case "progress":
		return strings.Contains(low, "course") || strings.Contains(low, "lesson")
	case "questions":
		return strings.Contains(low, "lesson") || strings.Contains(low, "workshop") || strings.Contains(low, "quiz") || strings.Contains(low, "question")
	default:
		return true
	}
}

func morningAirtimeOK(s string, rd RewardDay, has bool) bool {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 2500 || !studentFacingMorningOK(s) {
		return false
	}
	if !strings.Contains(s, "/invite") {
		return false
	}
	naira := strconv.Itoa(rd.Amount)
	if rd.Amount <= 0 {
		naira = "500"
	}
	if !strings.Contains(s, naira) {
		return false
	}
	low := strings.ToLower(s)
	if has && (rd.WinnerName == "" || !strings.Contains(low, strings.ToLower(rd.WinnerName))) {
		return false
	}
	if !strings.Contains(low, "lesson") && !strings.Contains(low, "workshop") {
		return false
	}
	return true
}

func airtimeReachOK(s string, has, reached bool) bool {
	if !has {
		return true
	}
	low := strings.ToLower(s)
	claims := strings.Contains(low, "wrote you") || strings.Contains(low, "written you") || strings.Contains(low, "privately")
	asks := strings.Contains(low, "open a private") || strings.Contains(low, "say hello")
	if reached {
		return claims && !asks
	}
	return !claims
}

func studentFacingMorningOK(s string) bool {
	low := strings.ToLower(s)
	for _, bad := range []string{"clubkonnect", "n8n", "worker", "desk", "score", "ranking", "zoho", "paystack", "ops bot"} {
		if strings.Contains(low, bad) {
			return false
		}
	}
	return true
}
