package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"gorm.io/gorm"
)

// styleProfilePromptTemplateRepository implements
// interfaces.StyleProfilePromptTemplateRepository against
// style_profile_prompt_templates (migration 000140). Rows are workspace
// scoped; the shipped template is code, not a row.
type styleProfilePromptTemplateRepository struct {
	db *gorm.DB
}

// NewStyleProfilePromptTemplateRepository wires the repo into the dig
// container.
func NewStyleProfilePromptTemplateRepository(
	db *gorm.DB,
) interfaces.StyleProfilePromptTemplateRepository {
	return &styleProfilePromptTemplateRepository{db: db}
}

// ListByTenant returns the workspace's templates, oldest first.
func (r *styleProfilePromptTemplateRepository) ListByTenant(
	ctx context.Context, tenantID uint64,
) ([]*types.StyleProfilePromptTemplate, error) {
	var rows []*types.StyleProfilePromptTemplate
	err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("created_at ASC, name ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// GetByTenantAndName returns (nil, nil) when the name is new.
func (r *styleProfilePromptTemplateRepository) GetByTenantAndName(
	ctx context.Context, tenantID uint64, name string,
) (*types.StyleProfilePromptTemplate, error) {
	var row types.StyleProfilePromptTemplate
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND name = ?", tenantID, name).
		First(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

// Create inserts a new template row.
func (r *styleProfilePromptTemplateRepository) Create(
	ctx context.Context, template *types.StyleProfilePromptTemplate,
) error {
	return r.db.WithContext(ctx).Create(template).Error
}

// UpdatePrompt replaces the prompt of an existing row.
func (r *styleProfilePromptTemplateRepository) UpdatePrompt(
	ctx context.Context, id, prompt string,
) error {
	return r.db.WithContext(ctx).
		Model(&types.StyleProfilePromptTemplate{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"prompt":     prompt,
			"updated_at": time.Now(),
		}).Error
}

// Delete removes a workspace row. The boolean reports whether a row was
// actually deleted.
func (r *styleProfilePromptTemplateRepository) Delete(
	ctx context.Context, tenantID uint64, id string,
) (bool, error) {
	res := r.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Delete(&types.StyleProfilePromptTemplate{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}
