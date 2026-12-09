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
}
