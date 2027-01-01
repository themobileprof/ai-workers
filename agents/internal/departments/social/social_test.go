package social

import "testing"

func TestNormalizeTypeAndPlatform(t *testing.T) {
	if NormalizeType("How to") != "how-to" {
		t.Fatal("how-to")
	}
	if NormalizeType("GEO") != "seo-cite" {
		t.Fatal("seo")
	}
	if NormalizePlatform("Twitter") != "x" {
		t.Fatal("x")
	}
	if NormalizePlatform("") != "linkedin" {
		t.Fatal("default platform")
	}
}

func TestContentTypesCoverLearningLoop(t *testing.T) {
	if len(ContentTypes()) < 6 {
		t.Fatal("types")
	}
	seen := map[string]bool{}
	for _, c := range ContentTypes() {
		if seen[c] || NormalizeType(c) != c {
			t.Fatalf("type %s", c)
		}
		seen[c] = true
	}
}
