package nexuscharcard

import (
	"testing"
)

func TestLoadFromPNG(t *testing.T) {
	card, err := LoadFromPNG("/home/user/01/ai-characters/Mirai-aicharactercards.com_.png")
	if err != nil {
		t.Fatalf("LoadFromPNG failed: %v", err)
	}
	if card.Data == nil {
		t.Fatal("card.Data is nil")
	}
	if card.Data.Name == "" {
		t.Error("expected non-empty name")
	}
	t.Logf("Loaded card: %s — tags: %v", card.Data.Name, card.Data.Tags)
}

func TestSystemPrompt(t *testing.T) {
	card, err := LoadFromPNG("/home/user/01/ai-characters/Mirai-aicharactercards.com_.png")
	if err != nil {
		t.Fatalf("LoadFromPNG failed: %v", err)
	}
	prompt := card.SystemPrompt("Anon")
	if prompt == "" {
		t.Error("expected non-empty system prompt")
	}
	t.Logf("System prompt (%d chars): %s...", len(prompt), prompt[:min(80, len(prompt))])
}

func TestListCards(t *testing.T) {
	cards, err := ListCards("/home/user/01/ai-characters")
	if err != nil {
		t.Fatalf("ListCards failed: %v", err)
	}
	if len(cards) == 0 {
		t.Error("expected at least one card")
	}
	t.Logf("Found %d cards", len(cards))
	for _, c := range cards[:min(5, len(cards))] {
		t.Logf("  %s", c.Name())
	}
}

func TestToAichatRole(t *testing.T) {
	card, err := LoadFromPNG("/home/user/01/ai-characters/Mirai-aicharactercards.com_.png")
	if err != nil {
		t.Fatalf("LoadFromPNG failed: %v", err)
	}
	role := card.ToAichatRole("Anon")
	if role == "" {
		t.Error("expected non-empty role content")
	}
}

func TestRenderPortrait(t *testing.T) {
	out, err := RenderPortrait(
		"/home/user/01/ai-characters/Mirai-aicharactercards.com_.png",
		DefaultGridOptions(),
	)
	if err != nil {
		t.Skipf("render skipped: %v", err)
	}
	if out == "" {
		t.Error("expected non-empty render output")
	}
	t.Logf("Rendered %d bytes of terminal art", len(out))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
