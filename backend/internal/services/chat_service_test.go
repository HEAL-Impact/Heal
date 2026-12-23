package services

import (
	"testing"

	"github.com/google/generative-ai-go/genai"
	"github.com/heal/internal/models"
)

func TestChatHistoryRoles(t *testing.T) {
	msgs := []models.ChatMessage{
		{Content: "Welcome back", SenderType: "ai"}, // dropped: history must open with a user turn
		{Content: "I feel unsafe at home", SenderType: "user"},
		{Content: "I'm here with you.", SenderType: "ai"},
		{Content: "   ", SenderType: "user"}, // dropped: empty
		{Content: "What can I do?", SenderType: "user"},
	}

	got := chatHistory(msgs)

	want := []struct{ role, text string }{
		{"user", "I feel unsafe at home"},
		{"model", "I'm here with you."},
		{"user", "What can I do?"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d turns, want %d", len(got), len(want))
	}
	for i, w := range want {
		if got[i].Role != w.role {
			t.Errorf("turn %d: role %q, want %q", i, got[i].Role, w.role)
		}
		if text, _ := got[i].Parts[0].(genai.Text); string(text) != w.text {
			t.Errorf("turn %d: text %q, want %q", i, text, w.text)
		}
	}
}

func TestChatHistoryEmpty(t *testing.T) {
	if got := chatHistory(nil); len(got) != 0 {
		t.Fatalf("got %d turns, want 0", len(got))
	}
}
