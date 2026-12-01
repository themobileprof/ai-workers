package admin

import (
	"context"
	"strings"
	"testing"

	"github.com/samuel/ai-workers/agents/internal/acadchat"
)

func TestAcademyOnboardTextIsShort(t *testing.T) {
	s := &Server{}
	got := s.academyOnboardText(context.Background(), acadchat.Inbound{
		Name:      "Ada",
		JoinNames: []string{"Bola"},
	})
	if !strings.Contains(got, "Welcome Bola") || !strings.Contains(got, "https://lms.themobileprof.com/mini-courses/scholarship") {
		t.Fatal(got)
	}
	if !strings.Contains(got, "/invite") || !strings.Contains(got, "₦500") {
		t.Fatalf("join should mention personal invite and airtime: %s", got)
	}
	if strings.Contains(strings.ToLower(got), "which course") || strings.Contains(strings.ToLower(got), "billing") || strings.Contains(strings.ToLower(got), "workshop") || strings.Contains(got, "Upcoming") {
		t.Fatalf("join should welcome then send them to the scholarship mini-course: %s", got)
	}
}
