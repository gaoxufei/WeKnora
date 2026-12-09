package service

import (
	"strings"
	"testing"

	"github.com/Tencent/WeKnora/internal/config"
	"github.com/Tencent/WeKnora/internal/types"
)

func TestSampleChunksPicksHeadMiddleTail(t *testing.T) {
	chunks := make([]*types.Chunk, 7)
	for i := range chunks {
		chunks[i] = &types.Chunk{ChunkIndex: i}
	}
	got := sampleChunks(chunks, 3)
	if len(got) != 3 {
		t.Fatalf("want 3 chunks, got %d", len(got))
	}
	want := []int{0, 3, 6}
	for i, chunk := range got {
		if chunk.ChunkIndex != want[i] {
			t.Fatalf("chunk %d: want index %d, got %d", i, want[i], chunk.ChunkIndex)
		}
	}
}

func TestSampleChunksKeepsShortDocumentsWhole(t *testing.T) {
	chunks := []*types.Chunk{{ChunkIndex: 0}, {ChunkIndex: 1}}
	got := sampleChunks(chunks, 3)
	if len(got) != 2 {
		t.Fatalf("want 2 chunks, got %d", len(got))
	}
}

func TestCleanStyleProfileOutputStripsCodeFence(t *testing.T) {
	body := "# 风格手册\n\n" + strings.Repeat("短句，一句一件事。", 40)
	response := &types.ChatResponse{Content: "```markdown\n" + body + "\n```"}
	got := cleanStyleProfileOutput(response)
	if strings.HasPrefix(got, "```") {
		t.Fatalf("code fence left in output: %q", got[:20])
	}
	if !strings.HasPrefix(got, "# 风格手册") {
		t.Fatalf("unexpected output head: %q", got[:20])
	}
}

func TestCleanStyleProfileOutputRejectsTrivialContent(t *testing.T) {
	if got := cleanStyleProfileOutput(&types.ChatResponse{Content: "太短"}); got != "" {
		t.Fatalf("want empty output, got %q", got)
	}
}

func TestIsStyleProfileManual(t *testing.T) {
	cases := []struct {
		doc         *types.Knowledge
		customTitle string
		want        bool
	}{
		{&types.Knowledge{Title: "张主任-风格手册", FileName: "张主任-风格手册.md"}, "", true},
		{&types.Knowledge{Title: "年初讲话", FileName: "2025-年初讲话.md"}, "", false},
		{&types.Knowledge{Title: "", FileName: "李局长-风格手册.md"}, "", true},
		{&types.Knowledge{Title: "张主任发言画像"}, "张主任发言画像", true},
		{&types.Knowledge{Title: "张主任发言画像"}, "李局长发言画像", false},
		{nil, "", false},
	}
	for _, c := range cases {
		if got := isStyleProfileManual(c.doc, c.customTitle); got != c.want {
			t.Fatalf("isStyleProfileManual(%+v, %q) = %v, want %v", c.doc, c.customTitle, got, c.want)
		}
	}
}

func TestResolveStyleProfilePromptPrefersKnowledgeBase(t *testing.T) {
	cfg := &config.Config{Conversation: &config.ConversationConfig{
		GenerateKBStyleProfilePrompt: "yaml prompt",
	}}
	kb := &types.KnowledgeBase{StyleProfileConfig: &types.KnowledgeBaseStyleProfileConfig{
		Prompt: "kb prompt",
	}}
	if got := resolveStyleProfilePrompt(cfg, kb); got != "kb prompt" {
		t.Fatalf("knowledge base prompt must win, got %q", got)
	}
	if got := resolveStyleProfilePrompt(cfg, &types.KnowledgeBase{}); got != "yaml prompt" {
		t.Fatalf("want yaml fallback, got %q", got)
	}
	if got := resolveStyleProfilePrompt(nil, nil); got != types.DefaultStyleProfilePrompt {
		t.Fatalf("want constant fallback, got %q", got)
	}
	if got := resolveStyleProfilePrompt(cfg, &types.KnowledgeBase{
		StyleProfileConfig: &types.KnowledgeBaseStyleProfileConfig{Prompt: "   "},
	}); got != "yaml prompt" {
		t.Fatalf("blank knowledge base prompt must fall back, got %q", got)
	}
}

func TestStyleProfileTitleFallsBack(t *testing.T) {
	kb := &types.KnowledgeBase{StyleProfileConfig: &types.KnowledgeBaseStyleProfileConfig{
		Title: "  张主任发言画像  ",
	}}
	if got := styleProfileTitle(kb); got != "张主任发言画像" {
		t.Fatalf("want configured title, got %q", got)
	}
	if got := styleProfileTitle(&types.KnowledgeBase{}); got != types.DefaultStyleProfileTitle {
		t.Fatalf("want default title, got %q", got)
	}
}

func TestFindGeneratedStyleProfile(t *testing.T) {
	docs := []*types.Knowledge{
		{ID: "a", Channel: types.ChannelWeb},
		{ID: "b", Channel: types.ChannelStyleProfile},
	}
	got := findGeneratedStyleProfile(docs)
	if got == nil || got.ID != "b" {
		t.Fatalf("want generated profile document b, got %+v", got)
	}
}
