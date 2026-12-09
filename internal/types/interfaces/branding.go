package interfaces

import (
	"context"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
)

// BrandingAssetRepository persists platform-wide binary branding assets.
// Reads tolerate a missing row ((nil, nil)); errors surface for real DB
// failures only.
type BrandingAssetRepository interface {
	Get(ctx context.Context, kind string) (*types.BrandingAsset, error)
	// GetMeta returns only updated_at, so branding metadata calls never
	// load the image bytes.
	GetMeta(ctx context.Context, kind string) (updatedAt time.Time, exists bool, err error)
	// Upsert writes the asset, refreshing updated_at.
	Upsert(ctx context.Context, asset *types.BrandingAsset) error
	Delete(ctx context.Context, kind string) error
}
