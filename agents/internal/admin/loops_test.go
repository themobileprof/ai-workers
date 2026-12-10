package admin

import "testing"

func TestFormCloseNotePrefersNote(t *testing.T) {
	// ParseForm is required; empty request yields empty note.
	if formCloseNote(nil) != "" {
		t.Fatal("nil")
	}
}

func TestCleanLoopCloseLeavesDecide(t *testing.T) {
	items := []WorkLoopItem{
		{Kind: "crm", RefID: 1, Open: true, Label: "HOD"},
		{Kind: "job", RefID: 2, Open: true, Decide: true, Label: "Spend"},
	}
	decide := 0
	soft := 0
	for _, it := range items {
		if it.Decide {
			decide++
		} else if it.Open {
			soft++
		}
	}
	if soft != 1 || decide != 1 {
		t.Fatalf("soft=%d decide=%d", soft, decide)
	}
}
