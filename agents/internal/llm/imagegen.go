package llm

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	defaultGeminiImageModel = "gemini-3.1-flash-lite-image"
	defaultGeminiNativeBase = "https://generativelanguage.googleapis.com/v1beta"
	maxGeneratedImageBytes  = 4 << 20
)

// ImageGenerator draws one still from a text prompt.
type ImageGenerator interface {
	GenerateImage(ctx context.Context, prompt, aspect string) (Image, error)
}

type geminiImageClient struct {
	client  *http.Client
	apiKey  string
	model   string
	baseURL string
}

// ImageGenFromEnv builds a Gemini image client when GEMINI_API_KEY or GOOGLE_API_KEY is set.
func ImageGenFromEnv() ImageGenerator {
	key := firstNonEmpty(os.Getenv("GEMINI_API_KEY"), os.Getenv("GOOGLE_API_KEY"))
	if key == "" {
		return nil
	}
	return NewGeminiImage(Config{
		Provider: ProviderGemini,
		Model:    firstNonEmpty(os.Getenv("GEMINI_IMAGE_MODEL"), defaultGeminiImageModel),
		APIKey:   key,
		BaseURL:  geminiNativeBase(os.Getenv("GEMINI_BASE_URL")),
		Timeout:  90 * time.Second,
	})
}

// NewGeminiImage talks to the native generateContent image API.
func NewGeminiImage(cfg Config) ImageGenerator {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 90 * time.Second
	}
	model := firstNonEmpty(cfg.Model, defaultGeminiImageModel)
	return &geminiImageClient{
		client:  &http.Client{Timeout: cfg.Timeout},
		apiKey:  cfg.APIKey,
		model:   model,
		baseURL: geminiNativeBase(cfg.BaseURL),
	}
}

func geminiNativeBase(base string) string {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" || strings.Contains(base, "/openai") {
		return defaultGeminiNativeBase
	}
	return base
}

func (g *geminiImageClient) GenerateImage(ctx context.Context, prompt, aspect string) (Image, error) {
	if g == nil {
		return Image{}, errors.New("Gemini image generation is not configured")
	}
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return Image{}, errors.New("image prompt is empty")
	}
	if aspect == "" {
		aspect = "1:1"
	}
	body := map[string]any{
		"contents": []map[string]any{
			{"role": "user", "parts": []map[string]any{{"text": prompt}}},
		},
		"generationConfig": map[string]any{
			"responseModalities": []string{"TEXT", "IMAGE"},
			"imageConfig": map[string]any{
				"aspectRatio": aspect,
				"imageSize":   "1K",
			},
		},
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return Image{}, err
	}
	url := g.baseURL + "/models/" + g.model + ":generateContent"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return Image{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", g.apiKey)
	res, err := g.client.Do(req)
	if err != nil {
		return Image{}, err
	}
	defer res.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(res.Body, 12<<20))
	if err != nil {
		return Image{}, err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Image{}, fmt.Errorf("gemini image HTTP %d: %s", res.StatusCode, clipErr(payload))
	}
	return parseGenerateImage(payload)
}

func parseGenerateImage(payload []byte) (Image, error) {
	var envelope struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					InlineData *struct {
						MIMEType string `json:"mimeType"`
						Data     string `json:"data"`
					} `json:"inlineData"`
					InlineDataSnake *struct {
						MIMEType string `json:"mime_type"`
						Data     string `json:"data"`
					} `json:"inline_data"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return Image{}, err
	}
	if envelope.Error != nil && envelope.Error.Message != "" {
		return Image{}, errors.New(envelope.Error.Message)
	}
	for _, cand := range envelope.Candidates {
		for _, part := range cand.Content.Parts {
			mime, data := "", ""
			if part.InlineData != nil {
				mime, data = part.InlineData.MIMEType, part.InlineData.Data
			} else if part.InlineDataSnake != nil {
				mime, data = part.InlineDataSnake.MIMEType, part.InlineDataSnake.Data
			}
			if data == "" {
				continue
			}
			decoded, err := base64.StdEncoding.DecodeString(data)
			if err != nil {
				return Image{}, err
			}
			if len(decoded) == 0 {
				continue
			}
			if len(decoded) > maxGeneratedImageBytes {
				return Image{}, errors.New("generated image is larger than 4 MB")
			}
			if mime == "" {
				mime = "image/png"
			}
			return Image{MIME: mime, Data: decoded}, nil
		}
	}
	return Image{}, errors.New("Gemini returned no image")
}

func clipErr(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 240 {
		return s[:240]
	}
	return s
}
