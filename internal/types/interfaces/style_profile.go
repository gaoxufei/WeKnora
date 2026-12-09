package interfaces

import (
	"context"

	"github.com/Tencent/WeKnora/internal/types"
)

// KnowledgeBaseStyleProfileService induces a reusable writing profile from a
// knowledge base's own documents and writes it back as a knowledge document.
type KnowledgeBaseStyleProfileService interface {
	// GenerateStyleProfile samples parsed documents, asks the configured chat
	// model for a Markdown profile, and stores it as a generated document.
	GenerateStyleProfile(ctx context.Context, kb *types.KnowledgeBase) (*types.StyleProfileResult, error)
	// ListPromptTemplates returns the shipped template plus the workspace's
	// stored templates.
	ListPromptTemplates(ctx context.Context, tenantID uint64) ([]*types.StyleProfilePromptTemplateView, error)
	// SavePromptTemplate creates a template, or updates the prompt of the
	// template with the same name in the workspace.
	SavePromptTemplate(
		ctx context.Context, tenantID uint64, createdBy, name, prompt string,
	) (*types.StyleProfilePromptTemplateView, error)
	// DeletePromptTemplate removes a workspace template. Built-in templates
	// are rejected.
	DeletePromptTemplate(ctx context.Context, tenantID uint64, id string) error
}
