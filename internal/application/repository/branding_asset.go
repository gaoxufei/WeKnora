package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// brandingAssetRepository implements interfaces.BrandingAssetRepository
// against the branding_assets table (migration 000141). Rows are keyed by
// kind and hold the raw bytes, so the public logo endpoint works the same
// on every storage backend.
type brandingAssetRepository struct {
	db *gorm.DB
}

// NewBrandingAssetRepository wires the repo into the dig container.
func NewBrandingAssetRepository(db *gorm.DB) interfaces.BrandingAssetRepository {
	return &brandingAssetRepository{db: db}
}

func (r *brandingAssetRepository) Get(ctx context.Context, kind string) (*types.BrandingAsset, error) {
	var asset types.BrandingAsset
	err := r.db.WithContext(ctx).Where("kind = ?", kind).First(&asset).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &asset, nil
}

func (r *brandingAssetRepository) GetMeta(ctx context.Context, kind string) (time.Time, bool, error) {
	var row struct{ UpdatedAt time.Time }
	err := r.db.WithContext(ctx).
		Model(&types.BrandingAsset{}).
		Select("updated_at").
		Where("kind = ?", kind).
		Take(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return time.Time{}, false, nil
		}
		return time.Time{}, false, err
	}
	return row.UpdatedAt, true, nil
}

func (r *brandingAssetRepository) Upsert(ctx context.Context, asset *types.BrandingAsset) error {
	asset.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "kind"}},
		DoUpdates: clause.AssignmentColumns([]string{"content_type", "data", "updated_at"}),
	}).Create(asset).Error
}

func (r *brandingAssetRepository) Delete(ctx context.Context, kind string) error {
	return r.db.WithContext(ctx).Where("kind = ?", kind).Delete(&types.BrandingAsset{}).Error
}
