package llm

import (
	"encoding/base64"
	"testing"
)

func TestParseGenerateImageReadsInlineData(t *testing.T) {
	png := base64.StdEncoding.EncodeToString([]byte{0x89, 0x50, 0x4e, 0x47})
	raw := []byte(`{"candidates":[{"content":{"parts":[{"text":"ok"},{"inlineData":{"mimeType":"image/png","data":"` + png + `"}}]}}]}`)
	img, err := parseGenerateImage(raw)
	if err != nil {
		t.Fatal(err)
	}
	if img.MIME != "image/png" || len(img.Data) != 4 {
		t.Fatalf("image %+v", img)
	}
}

func TestParseGenerateImageMissing(t *testing.T) {
	if _, err := parseGenerateImage([]byte(`{"candidates":[{"content":{"parts":[{"text":"no picture"}]}}]}`)); err == nil {
		t.Fatal("expected error")
	}
}

func TestGeminiNativeBaseStripsOpenAICompat(t *testing.T) {
	if got := geminiNativeBase("https://generativelanguage.googleapis.com/v1beta/openai"); got != defaultGeminiNativeBase {
		t.Fatalf("got %s", got)
	}
	if got := geminiNativeBase(""); got != defaultGeminiNativeBase {
		t.Fatalf("empty %s", got)
	}
}
