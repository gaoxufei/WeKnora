package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/google/uuid"
)

// ListPromptTemplates implements
// interfaces.KnowledgeBaseStyleProfileService. The shipped template is listed
// first and is not stored per workspace.
func (s *KnowledgeBaseStyleProfileService) ListPromptTemplates(
	ctx context.Context, tenantID uint64,
) ([]*types.StyleProfilePromptTemplateView, error) {
	out := types.BuiltinStyleProfilePromptTemplates()
	if tenantID == 0 || s.templateRepo == nil {
		return out, nil
	}
	rows, err := s.templateRepo.ListByTenant(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list style profile templates: %w", err)
	}
	for _, row := range rows {
		if row == nil {
			continue
		}
		out = append(out, &types.StyleProfilePromptTemplateView{
			ID:     row.ID,
			Name:   row.Name,
			Prompt: row.Prompt,
		})
	}
	return out, nil
}

// SavePromptTemplate implements
// interfaces.KnowledgeBaseStyleProfileService. A saved template with an
// existing name updates that template's prompt, so repeated saves stay
// idempotent instead of accumulating near-duplicates.
func (s *KnowledgeBaseStyleProfileService) SavePromptTemplate(
	ctx context.Context, tenantID uint64, createdBy, name, prompt string,
) (*types.StyleProfilePromptTemplateView, error) {
	name = strings.TrimSpace(name)
	prompt = strings.TrimSpace(prompt)
	if err := types.ValidateStyleProfileTemplate(name, prompt); err != nil {
		return nil, err
	}
	if s.templateRepo == nil || tenantID == 0 {
		return nil, types.ErrStyleProfileTemplateInvalid
	}

	existing, err := s.templateRepo.GetByTenantAndName(ctx, tenantID, name)
	if err != nil {
		return nil, fmt.Errorf("look up style profile template: %w", err)
	}
	if existing != nil {
		if err := s.templateRepo.UpdatePrompt(ctx, existing.ID, prompt); err != nil {
			return nil, fmt.Errorf("update style profile template: %w", err)
		}
		return &types.StyleProfilePromptTemplateView{
			ID:     existing.ID,
			Name:   existing.Name,
			Prompt: prompt,
		}, nil
	}

	now := time.Now()
	row := &types.StyleProfilePromptTemplate{
		ID:        uuid.New().String(),
		TenantID:  tenantID,
		Name:      name,
		Prompt:    prompt,
		CreatedBy: createdBy,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.templateRepo.Create(ctx, row); err != nil {
		// A concurrent save of the same name tripped the unique index; update
		// the winner instead of returning a confusing conflict.
		if winner, lookupErr := s.templateRepo.GetByTenantAndName(ctx, tenantID, name); lookupErr == nil &&
			winner != nil {
			if updateErr := s.templateRepo.UpdatePrompt(ctx, winner.ID, prompt); updateErr != nil {
				return nil, fmt.Errorf("update style profile template: %w", updateErr)
			}
			return &types.StyleProfilePromptTemplateView{
				ID:     winner.ID,
				Name:   winner.Name,
				Prompt: prompt,
			}, nil
		}
		return nil, fmt.Errorf("create style profile template: %w", err)
	}
	return &types.StyleProfilePromptTemplateView{
		ID:     row.ID,
		Name:   row.Name,
		Prompt: row.Prompt,
	}, nil
}

// DeletePromptTemplate implements
// interfaces.KnowledgeBaseStyleProfileService.
func (s *KnowledgeBaseStyleProfileService) DeletePromptTemplate(
	ctx context.Context, tenantID uint64, id string,
) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return types.ErrStyleProfileTemplateNotFound
	}
	if types.IsBuiltinStyleProfileTemplateID(id) {
		return types.ErrStyleProfileTemplateBuiltin
	}
	if s.templateRepo == nil || tenantID == 0 {
		return types.ErrStyleProfileTemplateNotFound
	}
	deleted, err := s.templateRepo.Delete(ctx, tenantID, id)
	if err != nil {
		return fmt.Errorf("delete style profile template: %w", err)
	}
	if !deleted {
		return types.ErrStyleProfileTemplateNotFound
	}
	return nil
}
