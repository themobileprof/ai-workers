package admin

import (
	"context"
	"testing"

	"github.com/samuel/ai-workers/agents/internal/acadchat"
)

func TestAcademyOnboardTextIsShort(t *testing.T) {
	s := &Server{}
	got := s.academyOnboardText(context.Background(), acadchat.Inbound{
		Name:      "Ada",
		JoinNames: []string{"Bola"},
	})
	if got != "Welcome Bola." {
		t.Fatalf("join should only welcome: %s", got)
	}
}
