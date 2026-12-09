package interfaces

import (
	"context"

	"github.com/Tencent/WeKnora/internal/types"
)

// StyleProfilePromptTemplateRepository stores workspace-owned style-profile
// prompt templates. Built-in templates live in code, not in this table.
type StyleProfilePromptTemplateRepository interface {
	// ListByTenant returns the workspace's templates, oldest first.
	ListByTenant(ctx context.Context, tenantID uint64) ([]*types.StyleProfilePromptTemplate, error)
	// GetByTenantAndName returns the workspace template with this name, or
	// (nil, nil) when none exists.
	GetByTenantAndName(ctx context.Context, tenantID uint64, name string) (*types.StyleProfilePromptTemplate, error)
	// Create inserts a new template row.
	Create(ctx context.Context, template *types.StyleProfilePromptTemplate) error
	// UpdatePrompt replaces the prompt of an existing row.
	UpdatePrompt(ctx context.Context, id, prompt string) error
	// Delete removes a workspace row. The boolean reports whether a row was
	// deleted.
	Delete(ctx context.Context, tenantID uint64, id string) (bool, error)
}
