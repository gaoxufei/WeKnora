package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
)

type fakeStyleProfileTemplateRepo struct {
	byID []*types.StyleProfilePromptTemplate
}

func (r *fakeStyleProfileTemplateRepo) ListByTenant(
	_ context.Context, tenantID uint64,
) ([]*types.StyleProfilePromptTemplate, error) {
	out := make([]*types.StyleProfilePromptTemplate, 0, len(r.byID))
	for _, row := range r.byID {
		if row.TenantID == tenantID {
			out = append(out, row)
		}
	}
	return out, nil
}

func (r *fakeStyleProfileTemplateRepo) GetByTenantAndName(
	_ context.Context, tenantID uint64, name string,
) (*types.StyleProfilePromptTemplate, error) {
	for _, row := range r.byID {
		if row.TenantID == tenantID && row.Name == name {
			return row, nil
		}
	}
	return nil, nil
}

func (r *fakeStyleProfileTemplateRepo) Create(
	_ context.Context, template *types.StyleProfilePromptTemplate,
) error {
	r.byID = append(r.byID, template)
	return nil
}

func (r *fakeStyleProfileTemplateRepo) UpdatePrompt(_ context.Context, id, prompt string) error {
	for _, row := range r.byID {
		if row.ID == id {
			row.Prompt = prompt
			return nil
		}
	}
	return errors.New("template not found")
}

func (r *fakeStyleProfileTemplateRepo) Delete(
	_ context.Context, tenantID uint64, id string,
) (bool, error) {
	for i, row := range r.byID {
		if row.ID == id && row.TenantID == tenantID {
			r.byID = append(r.byID[:i], r.byID[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

func TestListPromptTemplatesListsBuiltinFirst(t *testing.T) {
	repo := &fakeStyleProfileTemplateRepo{byID: []*types.StyleProfilePromptTemplate{{
		ID:       "saved-1",
		TenantID: 7,
		Name:     "我的模板",
		Prompt:   "prompt-1",
	}}}
	svc := &KnowledgeBaseStyleProfileService{templateRepo: repo}
	views, err := svc.ListPromptTemplates(context.Background(), 7)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	builtins := types.BuiltinStyleProfilePromptTemplates()
	if len(views) != len(builtins)+1 {
		t.Fatalf("want %d builtins + saved, got %d", len(builtins), len(views))
	}
	for i, builtin := range builtins {
		if !views[i].Builtin || views[i].ID != builtin.ID {
			t.Fatalf("builtin %d must come first, got %+v", i, views[i])
		}
	}
	saved := views[len(builtins)]
	if saved.ID != "saved-1" || saved.Builtin {
		t.Fatalf("unexpected saved template: %+v", saved)
	}
}

func TestSavePromptTemplateCreatesThenUpdatesSameName(t *testing.T) {
	repo := &fakeStyleProfileTemplateRepo{}
	svc := &KnowledgeBaseStyleProfileService{templateRepo: repo}

	created, err := svc.SavePromptTemplate(context.Background(), 7, "user-1", "领导风格", "第一版")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" || created.Builtin {
		t.Fatalf("unexpected created view: %+v", created)
	}
	if len(repo.byID) != 1 {
		t.Fatalf("want one row, got %d", len(repo.byID))
	}

	updated, err := svc.SavePromptTemplate(context.Background(), 7, "user-2", "领导风格", "第二版")
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.ID != created.ID {
		t.Fatalf("same name must reuse the row: %s != %s", updated.ID, created.ID)
	}
	if len(repo.byID) != 1 || repo.byID[0].Prompt != "第二版" {
		t.Fatalf("prompt not updated: %+v", repo.byID)
	}
}

func TestSavePromptTemplateRejectsBlankInput(t *testing.T) {
	svc := &KnowledgeBaseStyleProfileService{templateRepo: &fakeStyleProfileTemplateRepo{}}
	if _, err := svc.SavePromptTemplate(context.Background(), 7, "", "  ", "x"); !errors.Is(
		err, types.ErrStyleProfileTemplateInvalid,
	) {
		t.Fatalf("want invalid name error, got %v", err)
	}
	if _, err := svc.SavePromptTemplate(context.Background(), 7, "", "name", "  "); !errors.Is(
		err, types.ErrStyleProfileTemplateInvalid,
	) {
		t.Fatalf("want invalid prompt error, got %v", err)
	}
}

func TestDeletePromptTemplateRejectsBuiltinAndMissing(t *testing.T) {
	svc := &KnowledgeBaseStyleProfileService{templateRepo: &fakeStyleProfileTemplateRepo{}}
	if err := svc.DeletePromptTemplate(
		context.Background(), 7, types.BuiltinStyleProfileTemplateID,
	); !errors.Is(err, types.ErrStyleProfileTemplateBuiltin) {
		t.Fatalf("want builtin rejection, got %v", err)
	}
	if err := svc.DeletePromptTemplate(context.Background(), 7, "missing"); !errors.Is(
		err, types.ErrStyleProfileTemplateNotFound,
	) {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestBuiltinStyleProfilePromptTemplatesAreComplete(t *testing.T) {
	seen := make(map[string]bool)
	for _, template := range types.BuiltinStyleProfilePromptTemplates() {
		if template == nil {
			t.Fatal("nil builtin template")
		}
		if template.ID == "" || template.Name == "" || template.Prompt == "" {
			t.Fatalf("incomplete builtin template: %+v", template)
		}
		if !template.Builtin {
			t.Fatalf("builtin flag missing: %+v", template.ID)
		}
		if seen[template.ID] {
			t.Fatalf("duplicate builtin id %q", template.ID)
		}
		seen[template.ID] = true
		if !types.IsBuiltinStyleProfileTemplateID(template.ID) {
			t.Fatalf("builtin id not recognized: %s", template.ID)
		}
		if !strings.Contains(template.Prompt, "{{language}}") {
			t.Fatalf("builtin %s must keep the language placeholder", template.ID)
		}
		if !strings.Contains(template.Prompt, "<documents>") {
			t.Fatalf("builtin %s must treat documents as data", template.ID)
		}
	}
	if len(seen) < 2 {
		t.Fatalf("want several builtin templates, got %d", len(seen))
	}
}
