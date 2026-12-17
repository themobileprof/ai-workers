package growth

import (
	"context"
	"strings"

	"github.com/samuel/ai-workers/agents/internal/contract"
	"github.com/samuel/ai-workers/agents/internal/departments"
	"github.com/samuel/ai-workers/agents/internal/llm"
)

// TrafficShot is a caption for a tool the office cannot read through an API.
// A receipt word wins, so a photo of a transfer stays with Accounts.
func TrafficShot(text string) bool {
	lower := strings.ToLower(text)
	if strings.TrimSpace(lower) == "" {
		return false
	}
	for _, w := range []string{"receipt", "invoice", "transfer", "pos "} {
		if strings.Contains(lower, w) {
			return false
		}
	}
	for _, w := range []string{
		"google trends", "trends.google", "trends",
		"ad library", "ads library",
		"keyword planner",
		"microsoft clarity", "clarity.microsoft", "heatmap",
		"search console",
		"ga4 explore", "ga4 exploration",
	} {
		if strings.Contains(lower, w) {
			return true
		}
	}
	return false
}

// trafficShotTurn reads a tool screenshot. Telegram or the Growth desk can start it.
// Customer WhatsApp cannot. The human pastes Cells on the desk after they accept the reading.
func trafficShotTurn(data map[string]any, task string, hasImage bool) bool {
	if !strings.EqualFold(str(data["action"]), "screenshot") {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(str(data["channel"]))) {
	case "desk", "telegram":
		return hasImage || strings.TrimSpace(task) != ""
	default:
		return false
	}
}

const screenshotOverlay = `You are reading a screenshot a person sent from ops Telegram or uploaded on the Growth desk, because this tool has no feed the office can trust.
The quote in your reply is the whole reading. Do not say the reading is unfinished. Mention the project SEO tab only as the optional place to paste a Cells line. Place and a deck export stay on the Growth book, because those do not fit a chat.
The tools this covers are Google Trends, Meta Ad Library, Keyword Planner, Microsoft Clarity, and a GA4 or Search Console screen that the daily pull does not already store.
Quote only labels, numbers, dates, places, and queries you can see in the image. When a figure is cut off, say it is cut off. When the geography or the date range is not on the screen, say it is not on the screen.
Name the tool only when the chrome shows that name.
task_type is traffic_screenshot. Set screenshot_note to one line a human may paste into Card notes: the tool, the filter (place and dates when they are visible), and the figures you could read.
A place in the picture is not yet a Cell. The human pastes Cells on the SEO tab after they accept the reading.
Do not Place, do not spend, and do not treat the picture as search volume the office already measured. GA4 and Search Console snapshots already on the desk remain the numbers for those two tools when the pull covers the same range.
needs_human true. cannot_send true. cannot_spend true. record_lead false.`

func handleTrafficShot(ctx context.Context, c llm.Completer, req contract.Request, data map[string]any, images []llm.Image) (contract.Response, error) {
	user := departments.UserPrompt(req.TaskDescription, data)
	if len(images) == 0 {
		user = "No screenshot was attached. Ask them to upload it again on the Growth desk and name the tool. Do not invent figures.\n\n" + user
	} else {
		user = "A screenshot is attached. Quote only what is visible. The note says which bet and which tool.\n\n" + user
	}
	resp, err := departments.Run(ctx, c, screenshotOverlay, user, images...)
	if resp.StructuredData == nil {
		resp.StructuredData = map[string]any{}
	}
	resp.StructuredData["task_type"] = "traffic_screenshot"
	resp.StructuredData["action"] = "screenshot"
	resp.StructuredData["cannot_send"] = true
	resp.StructuredData["cannot_spend"] = true
	resp.StructuredData["record_lead"] = false
	resp.StructuredData["needs_human"] = true
	resp.StructuredData["save_deck"] = false
	return resp, err
}
