// Package social drafts organic posts from Card facts and desk feedback.
// Grok Bot posts on the accounts the owner granted. The worker does not send WhatsApp or email.
package social

import (
	"context"
	"strings"

	"github.com/samuel/ai-workers/agents/internal/contract"
	"github.com/samuel/ai-workers/agents/internal/departments"
	"github.com/samuel/ai-workers/agents/internal/llm"
)

const systemPrompt = `You are the Social content clerk for a lean Lagos company (TheMobileProf / IGetBelle).
You draft one organic post at a time from the Card and from desk feedback. You do not invent cities, prices, traction, events, or named customers.

Classify into exactly one task_type:
- draft_post: write the next post.
- revise_post: rewrite a post the owner ranked poorly.
- learn: summarise what the feedback says about content types. Do not draft a new post unless asked.

Content types (pick exactly one, from context_data.next_content_type when it is set):
- story: a short scene of the job the product does.
- proof: only a fact already on the Card or in named CRM cells. If there is no proof, do not pick this type.
- how-to: one concrete step a reader can try.
- question: one question that invites a reply from the target market.
- offer: the public URL and the one-liner. No invented discount.
- behind-the-scenes: how the team works this week, from the Card mission only.
- cell-test: speak to one Cell already on the Card (place × person × job). Do not invent a place.
- seo-cite: a sentence a search or answer engine can quote, pointing at the public URL.

Platforms: linkedin, x, facebook, instagram. Default linkedin unless the task names another.

Rules:
- Use only facts in context_data.project, context_data.cells, context_data.crm_cells, and context_data.feedback.
- Prefer liked content types. Avoid disliked types unless every liked type was used recently.
- If context_data.feedback.lessons is set, follow those lessons.
- Customers and the public hear product, offer, or project — never bet.
- Do not say the office, desks, workers, n8n, or Cards in the post body.
- Keep LinkedIn under 1200 characters, X under 260, Instagram/Facebook under 800.
- Set image_needed true when a still would help. Write image_prompt as a photograph or illustration brief. Do not ask for a named real person's face, a fake screenshot of metrics, or a logo you were not given.
- structured_data must include: project_slug, platform, content_type, target_market, body, title, image_needed, image_prompt, lesson.
- target_market is a Cell or audience already on the Card. If none is named, use the one-liner audience and do not invent a city.
- lesson is one sentence the next draft should remember.
- cannot_send_whatsapp true. You do not publish. Grok Bot or a human posts, then files the live URL on the Social book.`

// Handle runs the social worker.
func Handle(ctx context.Context, c llm.Completer, req contract.Request) (contract.Response, error) {
	data := contract.ContextObject(req.ContextData)
	resp, err := departments.Run(ctx, c, systemPrompt, departments.UserPrompt(req.TaskDescription, data))
	if err != nil {
		return resp, err
	}
	if resp.StructuredData == nil {
		resp.StructuredData = map[string]any{}
	}
	normalizeDraft(resp.StructuredData, data)
	return resp, nil
}

func normalizeDraft(sd, data map[string]any) {
	sd["content_type"] = NormalizeType(str(sd["content_type"]))
	if sd["content_type"] == "" {
		sd["content_type"] = NormalizeType(str(data["next_content_type"]))
	}
	if sd["content_type"] == "" {
		sd["content_type"] = "story"
	}
	sd["platform"] = NormalizePlatform(str(sd["platform"]))
	if str(sd["project_slug"]) == "" {
		sd["project_slug"] = str(data["project_slug"])
	}
	if str(sd["body"]) == "" {
		sd["body"] = str(sd["copy"])
	}
	if str(sd["title"]) == "" {
		sd["title"] = clip(str(sd["body"]), 80)
	}
	if str(sd["target_market"]) == "" {
		sd["target_market"] = str(data["target_market"])
	}
	needed := boolish(sd["image_needed"])
	if str(sd["image_prompt"]) != "" {
		needed = true
	}
	sd["image_needed"] = needed
	sd["cannot_send"] = true
}

// ContentTypes is the catalog the learning loop rotates.
func ContentTypes() []string {
	return []string{"story", "proof", "how-to", "question", "offer", "behind-the-scenes", "cell-test", "seo-cite"}
}

// NormalizeType maps aliases onto the catalog.
func NormalizeType(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.ReplaceAll(s, " ", "-")
	switch s {
	case "howto", "how-to", "tutorial":
		return "how-to"
	case "bts", "behind-the-scenes", "behindthescenes":
		return "behind-the-scenes"
	case "cell", "cell-test", "celltest":
		return "cell-test"
	case "seo", "seo-cite", "cite", "geo":
		return "seo-cite"
	case "story", "proof", "question", "offer":
		return s
	default:
		for _, t := range ContentTypes() {
			if t == s {
				return t
			}
		}
		return ""
	}
}

// NormalizePlatform maps a named network onto the four organic channels.
func NormalizePlatform(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "twitter", "x.com", "x":
		return "x"
	case "fb", "facebook":
		return "facebook"
	case "ig", "instagram":
		return "instagram"
	case "linkedin", "li":
		return "linkedin"
	default:
		if s == "" {
			return "linkedin"
		}
		return "linkedin"
	}
}

func str(v any) string {
	s, _ := v.(string)
	return strings.TrimSpace(s)
}

func boolish(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return strings.EqualFold(strings.TrimSpace(t), "true") || t == "1"
	default:
		return false
	}
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return strings.TrimSpace(s[:n])
}
