// Package acadchat is the Academy Telegram student assistant (not the office ops bot).
package acadchat

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	"github.com/samuel/ai-workers/agents/internal/opschat"
)

const (
	KindSkip    = "skip"
	KindHelp    = "help"
	KindRefuse  = "refuse"
	KindOnboard = "onboard"
	KindLink    = "link"
	KindStart   = "start"
	KindInvite  = "invite"
	KindWork    = "work"
)

const DefaultWebhookSecret = "acadTelegram00001_acadTg000000trig01"
const DefaultWebhookURL = "https://workers.themobileprof.com/webhook/telegram-academy/webhook"

// Inbound is one Academy Telegram update.
type Inbound struct {
	ChatID    string
	FromID    string
	Username  string
	Name      string
	Text      string
	Group     bool
	FromBot   bool
	Join      bool
	JoinNames []string
	HasPhoto  bool
	MigrateTo string
	// ReplyToBot is true when this message answers the Academy bot.
	ReplyToBot bool
	// Mentions are @usernames in the text, without the @, lowercased.
	Mentions []string
	// MentionedBot is true when Telegram tagged a bot with a text mention.
	MentionedBot bool
}

type Decision struct {
	Kind    string
	Task    string
	Reply   string
	Email   string
	RefCode string
}

type tgUpdate struct {
	Message      *tgMessage    `json:"message"`
	MyChatMember *tgChatMember `json:"my_chat_member"`
}

type tgChatMember struct {
	Chat          tgChat `json:"chat"`
	NewChatMember *struct {
		Status string `json:"status"`
		User   tgUser `json:"user"`
	} `json:"new_chat_member"`
}

type tgMessage struct {
	From              tgUser     `json:"from"`
	Chat              tgChat     `json:"chat"`
	Text              string     `json:"text"`
	Caption           string     `json:"caption"`
	Photo             []any      `json:"photo"`
	NewChatMembers    []tgUser   `json:"new_chat_members"`
	MigrateToChatID   int64      `json:"migrate_to_chat_id"`
	MigrateFromChatID int64      `json:"migrate_from_chat_id"`
	ReplyTo           *tgMessage `json:"reply_to_message"`
	Entities          []tgEntity `json:"entities"`
	CaptionEntities   []tgEntity `json:"caption_entities"`
}

type tgEntity struct {
	Type   string  `json:"type"`
	Offset int     `json:"offset"`
	Length int     `json:"length"`
	User   *tgUser `json:"user"`
}

type tgUser struct {
	ID       int64  `json:"id"`
	IsBot    bool   `json:"is_bot"`
	Name     string `json:"first_name"`
	Username string `json:"username"`
}

type tgChat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

func ParseUpdate(raw []byte) (Inbound, bool) {
	var u tgUpdate
	if json.Unmarshal(raw, &u) != nil {
		return Inbound{}, false
	}
	if u.MyChatMember != nil && u.MyChatMember.NewChatMember != nil {
		st := strings.ToLower(u.MyChatMember.NewChatMember.Status)
		if st == "member" || st == "administrator" {
			ch := u.MyChatMember.Chat
			in := Inbound{
				ChatID:  strconv.FormatInt(ch.ID, 10),
				FromID:  strconv.FormatInt(u.MyChatMember.NewChatMember.User.ID, 10),
				Group:   ch.Type == "group" || ch.Type == "supergroup",
				Join:    true,
				FromBot: u.MyChatMember.NewChatMember.User.IsBot,
				Name:    u.MyChatMember.NewChatMember.User.Name,
			}
			return in, in.ChatID != ""
		}
		return Inbound{}, false
	}
	if u.Message == nil {
		return Inbound{}, false
	}
	m := u.Message
	in := Inbound{
		ChatID:   strconv.FormatInt(m.Chat.ID, 10),
		FromID:   strconv.FormatInt(m.From.ID, 10),
		Username: m.From.Username,
		Name:     m.From.Name,
		FromBot:  m.From.IsBot,
		Group:    m.Chat.Type == "group" || m.Chat.Type == "supergroup",
		Text:     strings.TrimSpace(m.Text),
		HasPhoto: len(m.Photo) > 0,
	}
	if in.Text == "" {
		in.Text = strings.TrimSpace(m.Caption)
	}
	if m.ReplyTo != nil && m.ReplyTo.From.IsBot {
		in.ReplyToBot = true
	}
	ents := append(m.Entities, m.CaptionEntities...)
	in.Mentions = mentionNames(in.Text, ents)
	in.MentionedBot = mentionedBot(ents)
	for _, p := range m.NewChatMembers {
		if p.IsBot {
			continue
		}
		in.Join = true
		n := strings.TrimSpace(p.Name)
		if n == "" {
			n = strings.TrimSpace(p.Username)
		}
		if n != "" {
			in.JoinNames = append(in.JoinNames, n)
		}
		if in.FromID == strconv.FormatInt(m.From.ID, 10) && p.ID != 0 {
			in.FromID = strconv.FormatInt(p.ID, 10)
			in.Name = p.Name
			in.Username = p.Username
		}
	}
	if m.MigrateToChatID != 0 {
		in.MigrateTo = strconv.FormatInt(m.MigrateToChatID, 10)
	}
	if m.MigrateFromChatID != 0 && in.MigrateTo == "" {
		in.MigrateTo = in.ChatID
		in.ChatID = strconv.FormatInt(m.MigrateFromChatID, 10)
	}
	if in.FromBot && !in.Join {
		return in, in.MigrateTo != ""
	}
	if in.ChatID == "" {
		return in, false
	}
	if in.Text == "" && !in.Join && !in.HasPhoto && in.MigrateTo == "" {
		return in, false
	}
	return in, true
}

func HelpText() string {
	return strings.Join([]string{
		"Hi — I'm the Academy host in this room.",
		"Talk about your course. No prefix needed. /cm if you want to be sure I pick it up.",
		"Stuck on a workshop? Just say so — I will ask you what I need, one thing at a time, then tell you exactly what to type.",
		"I stay quiet when you are just chatting.",
		"Payment or your own billing: DM me the email on your LMS account (https://lms.themobileprof.com). I will not quote receipts in the group.",
		"Bring a friend: type /invite and I send you a link to share. Every other day I post ₦500 airtime for whoever showed up most (questions, this room, invites), even if nobody earned it. On the other days, when the class is talking, I check in in the morning.",
	}, "\n")
}

func GroupEmailText() string {
	return "Do not put your LMS email in the group. Open a private chat with this bot and send that address there. I will not quote receipts here."
}

func RefuseText() string {
	return "This room is for your course. Ask about a lesson, or DM me the email on your LMS account for payment. I cannot help with that command here."
}

var (
	helpRe   = regexp.MustCompile(`^/(help)(?:@\w+)?\b`)
	startRe  = regexp.MustCompile(`(?i)^/start(?:@\w+)?(?:\s+(\S+))?`)
	inviteRe = regexp.MustCompile(`(?i)^/invite(?:@\w+)?\b`)
	opsRe    = regexp.MustCompile(`^/(approve|kill|stop|accounts|ops|legal|hr|seo|growth|social|crm|validate|today|pm|idea|file)(?:@\w+)?\b`)
	cmRe     = regexp.MustCompile(`^(?:/community|/cm)(?:@\w+)?\b\s*`)
	emailRe  = regexp.MustCompile(`(?i)[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}`)
	payAskRe = regexp.MustCompile(`(?i)\b(pay|paid|payment|billing|invoice|receipt|checkout|enrol+?|enroll)\b`)
)

func Decide(in Inbound) Decision {
	if in.FromBot && !in.Join {
		return Decision{Kind: KindSkip}
	}
	if in.Join {
		who := strings.Join(in.JoinNames, ", ")
		if who == "" {
			who = strings.TrimSpace(in.Name)
		}
		if who == "" {
			who = "there"
		}
		return Decision{Kind: KindOnboard, Task: "Welcome " + who + " to the Academy Telegram room."}
	}
	text := strings.TrimSpace(in.Text)
	if m := startRe.FindStringSubmatch(text); m != nil {
		code := referralCodeOf(m[1])
		if in.Group {
			return Decision{Kind: KindHelp, Reply: HelpText()}
		}
		return Decision{Kind: KindStart, RefCode: code, Task: text}
	}
	if inviteRe.MatchString(text) {
		return Decision{Kind: KindInvite, Task: text}
	}
	if helpRe.MatchString(text) {
		return Decision{Kind: KindHelp, Reply: HelpText()}
	}
	if opsRe.MatchString(text) {
		return Decision{Kind: KindRefuse, Reply: RefuseText()}
	}
	task := strings.TrimSpace(cmRe.ReplaceAllString(text, ""))
	if in.Group {
		if firstEmail(task) != "" {
			return Decision{Kind: KindHelp, Reply: GroupEmailText()}
		}
	} else if em := firstEmail(task); em != "" {
		return Decision{Kind: KindLink, Email: em, Task: task}
	}
	if task == "" && in.HasPhoto {
		if in.Group {
			task = "Someone posted a photo in the group. If it looks like a receipt or payment, do not quote status — tell them to DM this bot the email on their LMS account. If it is a study screenshot, ask which course title and lesson."
		} else {
			task = "Student sent a photo. If it is a receipt, ask for the email on their LMS account. Do not invent paid/unpaid. If it is a study screenshot, ask which course title and lesson."
		}
	}
	if task == "" {
		if in.Group {
			return Decision{Kind: KindSkip}
		}
		task = "The student opened a private chat and has not asked anything yet. Say you are here, then wait. Do not treat them as a new join. Do not mention the Scholarship course or /invite."
	}
	if LooksLikePayment(task) && in.Group {
		task += "\n(Payment asked in a group: do not quote billing status. Tell them to DM this bot the LMS email.)"
	}
	return Decision{Kind: KindWork, Task: task}
}

// CalledBot reports whether the message is aimed at the Academy bot: a command, a reply to the bot, or an @mention of it.
func CalledBot(in Inbound, botUsername string) bool {
	text := strings.TrimSpace(in.Text)
	if strings.HasPrefix(text, "/") {
		return true
	}
	if in.ReplyToBot || in.MentionedBot {
		return true
	}
	want := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(botUsername), "@"))
	if want == "" {
		return false
	}
	for _, name := range in.Mentions {
		if name == want {
			return true
		}
	}
	return strings.Contains(strings.ToLower(text), "@"+want)
}

func mentionedBot(entities []tgEntity) bool {
	for _, ent := range entities {
		if ent.Type == "text_mention" && ent.User != nil && ent.User.IsBot {
			return true
		}
	}
	return false
}

func mentionNames(text string, entities []tgEntity) []string {
	seen := map[string]bool{}
	var out []string
	add := func(raw string) {
		name := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(raw), "@"))
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		out = append(out, name)
	}
	for _, ent := range entities {
		if ent.Type != "mention" || ent.Length <= 0 {
			continue
		}
		// Telegram offsets are UTF-16. Usernames are ASCII, so a byte slice is enough when the span is plain.
		runes := []rune(text)
		if ent.Offset < 0 || ent.Offset+ent.Length > len(runes) {
			continue
		}
		add(string(runes[ent.Offset : ent.Offset+ent.Length]))
	}
	for _, part := range strings.Fields(text) {
		if strings.HasPrefix(part, "@") {
			add(strings.Trim(part, ".,!?;:"))
		}
	}
	return out
}

func referralCodeOf(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.TrimPrefix(s, "r_")
	s = strings.TrimPrefix(s, "ref_")
	s = strings.TrimPrefix(s, "ref-")
	return strings.Trim(s, "/")
}

func firstEmail(s string) string {
	m := emailRe.FindString(s)
	return strings.ToLower(strings.TrimSpace(m))
}

func LooksLikePayment(text string) bool {
	return payAskRe.MatchString(text)
}

func ClipText(s string) string {
	return opschat.ClipText(s)
}
