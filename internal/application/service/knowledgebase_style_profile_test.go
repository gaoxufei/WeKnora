package service

import (
	"strings"
	"testing"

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
		doc  *types.Knowledge
		want bool
	}{
		{&types.Knowledge{Title: "张主任-风格手册", FileName: "张主任-风格手册.md"}, true},
		{&types.Knowledge{Title: "年初讲话", FileName: "2025-年初讲话.md"}, false},
		{&types.Knowledge{Title: "", FileName: "李局长-风格手册.md"}, true},
		{nil, false},
	}
	for _, c := range cases {
		if got := isStyleProfileManual(c.doc); got != c.want {
			t.Fatalf("isStyleProfileManual(%+v) = %v, want %v", c.doc, got, c.want)
		}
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
