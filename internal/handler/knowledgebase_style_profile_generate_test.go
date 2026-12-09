package handler

import (
	"strings"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplyStyleProfileOverrides(t *testing.T) {
	kb := &types.KnowledgeBase{StyleProfileConfig: &types.KnowledgeBaseStyleProfileConfig{
		Prompt: "stored prompt",
		Title:  "stored title",
	}}

	same, err := applyStyleProfileOverrides(kb, StyleProfileGenerateRequest{})
	require.NoError(t, err)
	assert.Same(t, kb, same, "no overrides keeps the stored knowledge base")

	prompt := "unsaved prompt"
	got, err := applyStyleProfileOverrides(kb, StyleProfileGenerateRequest{Prompt: &prompt})
	require.NoError(t, err)
	require.NotNil(t, got.StyleProfileConfig)
	assert.Equal(t, "unsaved prompt", got.StyleProfileConfig.Prompt)
	assert.Equal(t, "stored title", got.StyleProfileConfig.Title, "an omitted title stays")
	assert.Equal(t, "stored prompt", kb.StyleProfileConfig.Prompt,
		"the stored configuration must not be mutated")

	blank := ""
	got, err = applyStyleProfileOverrides(kb, StyleProfileGenerateRequest{Prompt: &blank, Title: &blank})
	require.NoError(t, err)
	assert.Empty(t, got.StyleProfileConfig.Prompt, "an explicit blank falls back to the default")
	assert.Empty(t, got.StyleProfileConfig.Title)

	tooLong := strings.Repeat("x", types.MaxStyleProfilePromptRunes+1)
	_, err = applyStyleProfileOverrides(kb, StyleProfileGenerateRequest{Prompt: &tooLong})
	require.Error(t, err, "oversized prompts are rejected before the model call")
}
