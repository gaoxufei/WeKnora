package service

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/Tencent/WeKnora/internal/config"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/models/chat"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

const (
	// styleProfileMaxDocuments bounds how many documents one induction reads.
	styleProfileMaxDocuments = 8
	// styleProfileChunksPerDocument samples head, middle and tail of a file so
	// openings, body paragraphs and closings all reach the model.
	styleProfileChunksPerDocument = 3
	// styleProfileChunkRunes bounds one excerpt; style lives in sentences, not
	// in whole chapters.
	styleProfileChunkRunes = 1500
	// styleProfileTotalRunes bounds the whole prompt body.
	styleProfileTotalRunes = 14000
	// styleProfileDefaultMaxTokens is the completion budget for the Markdown
	// profile. A seven-section manual needs far more than the 2k description
	// budget; operators can raise it without a rebuild.
	styleProfileDefaultMaxTokens = 8192
	// styleProfileMaxTokensEnv overrides the completion budget.
	styleProfileMaxTokensEnv = "STYLE_PROFILE_MAX_TOKENS"
)

// styleProfileDefaultPrompt falls back when neither the knowledge base nor
// the YAML template names a prompt. The knowledge base wins.
const styleProfileDefaultPrompt = types.DefaultStyleProfilePrompt

// KnowledgeBaseStyleProfileService induces a style profile from the knowledge
// base's own documents and stores it back as a generated Markdown document.
type KnowledgeBaseStyleProfileService struct {
	config           *config.Config
	knowledgeRepo    interfaces.KnowledgeRepository
	chunkRepo        interfaces.ChunkRepository
	modelService     interfaces.ModelService
	knowledgeService interfaces.KnowledgeService
	templateRepo     interfaces.StyleProfilePromptTemplateRepository
}

// NewKnowledgeBaseStyleProfileService constructs the service.
func NewKnowledgeBaseStyleProfileService(
	cfg *config.Config,
	knowledgeRepo interfaces.KnowledgeRepository,
	chunkRepo interfaces.ChunkRepository,
	modelService interfaces.ModelService,
	knowledgeService interfaces.KnowledgeService,
	templateRepo interfaces.StyleProfilePromptTemplateRepository,
) interfaces.KnowledgeBaseStyleProfileService {
	return &KnowledgeBaseStyleProfileService{
		config:           cfg,
		knowledgeRepo:    knowledgeRepo,
		chunkRepo:        chunkRepo,
		modelService:     modelService,
		knowledgeService: knowledgeService,
		templateRepo:     templateRepo,
	}
}

type styleExcerpt struct {
	title  string
	chunks []string
}

// GenerateStyleProfile implements interfaces.KnowledgeBaseStyleProfileService.
func (s *KnowledgeBaseStyleProfileService) GenerateStyleProfile(
	ctx context.Context, kb *types.KnowledgeBase,
) (*types.StyleProfileResult, error) {
	if kb == nil || kb.ID == "" || kb.Type != types.KnowledgeBaseTypeDocument {
		return nil, types.ErrStyleProfileUnsupported
	}
	docs, err := s.knowledgeRepo.ListKnowledgeByKnowledgeBaseID(ctx, kb.TenantID, kb.ID)
	if err != nil {
		return nil, fmt.Errorf("list knowledge for style profile: %w", err)
	}
	effectiveTitle := styleProfileTitle(kb)
	excerpts, titles, err := s.collectExcerpts(ctx, kb, docs, effectiveTitle)
	if err != nil {
		return nil, err
	}
	if len(excerpts) == 0 {
		return nil, types.ErrStyleProfileNoMaterial
	}

	modelID := strings.TrimSpace(kb.SummaryModelID)
	if modelID == "" {
		return nil, types.ErrStyleProfileModelNotConfigured
	}
	chatModel, err := s.modelService.GetChatModel(ctx, modelID)
	if err != nil {
		return nil, fmt.Errorf("get chat model %s: %w", modelID, err)
	}

	systemPrompt := resolveStyleProfilePrompt(s.config, kb)
	systemPrompt = types.RenderPromptPlaceholders(systemPrompt, types.PlaceholderValues{
		"language": types.LanguageNameFromContext(ctx),
	})

	thinking := false
	response, err := chatModel.Chat(types.WithLLMCallMetadata(ctx, "knowledge_base_style_profile", ""), []chat.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: renderStyleMaterial(kb, excerpts)},
	}, &chat.ChatOptions{
		Temperature:    0.2,
		MaxTokens:      styleProfileMaxTokens(),
		Thinking:       &thinking,
		PromptCacheKey: "kb-style:" + kb.ID,
	})
	if err != nil {
		return nil, fmt.Errorf("generate style profile: %w", err)
	}
	content := cleanStyleProfileOutput(response)
	if content == "" {
		return nil, types.ErrStyleProfileEmptyOutput
	}

	title := effectiveTitle
	payload := &types.ManualKnowledgePayload{
		Title:   title,
		Content: content,
		Status:  types.ManualKnowledgeStatusPublish,
	}
	created := true
	knowledgeID := ""
	if existing := findGeneratedStyleProfile(docs); existing != nil {
		updated, err := s.knowledgeService.UpdateManualKnowledge(ctx, existing.ID, payload)
		if err != nil {
			return nil, fmt.Errorf("update style profile document: %w", err)
		}
		created = false
		knowledgeID = updated.ID
	} else {
		generated, err := s.knowledgeService.CreateKnowledgeFromManual(ctx, kb.ID, payload, types.ChannelStyleProfile)
		if err != nil {
			return nil, fmt.Errorf("create style profile document: %w", err)
		}
		knowledgeID = generated.ID
	}

	logger.Infof(ctx, "[StyleProfile] generated for kb=%s docs=%d model=%s len=%d created=%t",
		kb.ID, len(excerpts), modelID, len([]rune(content)), created)
	return &types.StyleProfileResult{
		KnowledgeID:   knowledgeID,
		Title:         title,
		Content:       content,
		ModelID:       modelID,
		DocumentCount: len(excerpts),
		Documents:     titles,
		Created:       created,
	}, nil
}

// collectExcerpts selects documents evenly across the knowledge base and
// samples up to three text chunks from each, bounded by the prompt budget.
func (s *KnowledgeBaseStyleProfileService) collectExcerpts(
	ctx context.Context, kb *types.KnowledgeBase, docs []*types.Knowledge, customTitle string,
) ([]styleExcerpt, []string, error) {
	candidates := make([]*types.Knowledge, 0, len(docs))
	for _, doc := range docs {
		if doc == nil || doc.Channel == types.ChannelStyleProfile {
			continue
		}
		if doc.ParseStatus != types.ParseStatusCompleted || doc.EnableStatus != "enabled" {
			continue
		}
		if strings.TrimSpace(doc.Title) == "" && strings.TrimSpace(doc.FileName) == "" {
			continue
		}
		if isStyleProfileManual(doc, customTitle) {
			continue
		}
		candidates = append(candidates, doc)
	}
	if len(candidates) == 0 {
		return nil, nil, nil
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].CreatedAt.Before(candidates[j].CreatedAt)
	})

	// Spread the sample across time instead of reading only the latest files.
	picked := candidates
	if len(picked) > styleProfileMaxDocuments {
		picked = make([]*types.Knowledge, 0, styleProfileMaxDocuments)
		step := float64(len(candidates)-1) / float64(styleProfileMaxDocuments-1)
		for i := range styleProfileMaxDocuments {
			picked = append(picked, candidates[int(step*float64(i))])
		}
	}

	excerpts := make([]styleExcerpt, 0, len(picked))
	titles := make([]string, 0, len(picked))
	total := 0
	for _, doc := range picked {
		chunks, err := s.chunkRepo.ListChunksByKnowledgeID(ctx, kb.TenantID, doc.ID)
		if err != nil {
			return nil, nil, fmt.Errorf("list chunks for %s: %w", doc.ID, err)
		}
		if len(chunks) == 0 {
			continue
		}
		sort.SliceStable(chunks, func(i, j int) bool { return chunks[i].ChunkIndex < chunks[j].ChunkIndex })
		selected := sampleChunks(chunks, styleProfileChunksPerDocument)
		parts := make([]string, 0, len(selected))
		for _, chunk := range selected {
			text := truncateStyleRunes(strings.TrimSpace(chunk.Content), styleProfileChunkRunes)
			if len([]rune(text)) < 60 {
				continue
			}
			parts = append(parts, text)
			total += len([]rune(text))
			if total >= styleProfileTotalRunes {
				break
			}
		}
		if len(parts) == 0 {
			continue
		}
		excerpts = append(excerpts, styleExcerpt{title: displayDocTitle(doc), chunks: parts})
		titles = append(titles, displayDocTitle(doc))
		if total >= styleProfileTotalRunes {
			break
		}
	}
	return excerpts, titles, nil
}

// sampleChunks picks head, middle and tail, de-duplicated.
func sampleChunks(chunks []*types.Chunk, limit int) []*types.Chunk {
	if len(chunks) <= limit {
		return chunks
	}
	indices := []int{0, len(chunks) / 2, len(chunks) - 1}
	seen := make(map[int]bool, len(indices))
	out := make([]*types.Chunk, 0, limit)
	for _, idx := range indices {
		if idx < 0 || idx >= len(chunks) || seen[idx] {
			continue
		}
		seen[idx] = true
		out = append(out, chunks[idx])
		if len(out) == limit {
			break
		}
	}
	return out
}

func renderStyleMaterial(kb *types.KnowledgeBase, excerpts []styleExcerpt) string {
	var b strings.Builder
	b.WriteString("知识库名称：")
	b.WriteString(strings.TrimSpace(kb.Name))
	if desc := strings.TrimSpace(kb.Description); desc != "" {
		b.WriteString("\n知识库描述：")
		b.WriteString(desc)
	}
	b.WriteString("\n\n<documents>\n")
	for i, excerpt := range excerpts {
		fmt.Fprintf(&b, "<document index=\"%d\" title=%q>\n", i+1, excerpt.title)
		for _, chunk := range excerpt.chunks {
			b.WriteString(chunk)
			b.WriteString("\n---\n")
		}
		b.WriteString("</document>\n")
	}
	b.WriteString("</documents>")
	return b.String()
}

func styleProfileMaxTokens() int {
	if raw := strings.TrimSpace(os.Getenv(styleProfileMaxTokensEnv)); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			return n
		}
	}
	return styleProfileDefaultMaxTokens
}

// cleanStyleProfileOutput strips a wrapping code fence and rejects prose-free
// empties.
func cleanStyleProfileOutput(response *types.ChatResponse) string {
	if response == nil {
		return ""
	}
	content := strings.TrimSpace(response.Content)
	if strings.HasPrefix(content, "```") {
		if idx := strings.Index(content, "\n"); idx >= 0 {
			content = content[idx+1:]
		}
		content = strings.TrimSuffix(strings.TrimSpace(content), "```")
		content = strings.TrimSpace(content)
	}
	if len([]rune(content)) < 200 {
		return ""
	}
	return content
}

func findGeneratedStyleProfile(docs []*types.Knowledge) *types.Knowledge {
	for _, doc := range docs {
		if doc != nil && doc.Channel == types.ChannelStyleProfile {
			return doc
		}
	}
	return nil
}

// resolveStyleProfilePrompt picks the prompt in precedence order: the
// knowledge base's own prompt, then the YAML template, then the constant.
func resolveStyleProfilePrompt(cfg *config.Config, kb *types.KnowledgeBase) string {
	if kb != nil && kb.StyleProfileConfig != nil {
		if prompt := strings.TrimSpace(kb.StyleProfileConfig.Prompt); prompt != "" {
			return prompt
		}
	}
	if cfg != nil && cfg.Conversation != nil {
		if prompt := strings.TrimSpace(cfg.Conversation.GenerateKBStyleProfilePrompt); prompt != "" {
			return prompt
		}
	}
	return styleProfileDefaultPrompt
}

// styleProfileTitle returns the generated document title: the knowledge base's
// own title, or the deployment default.
func styleProfileTitle(kb *types.KnowledgeBase) string {
	if kb != nil && kb.StyleProfileConfig != nil {
		if title := strings.TrimSpace(kb.StyleProfileConfig.Title); title != "" {
			return title
		}
	}
	return types.DefaultStyleProfileTitle
}

// isStyleProfileManual reports whether a document is a hand-written or
// previously generated style manual rather than historical source material.
// Generated manuals are excluded by channel; this catches hand-written ones by
// the deployment marker and by the knowledge base's own title.
func isStyleProfileManual(doc *types.Knowledge, customTitle string) bool {
	if doc == nil {
		return false
	}
	markers := []string{types.StyleProfileManualMarker}
	if title := strings.TrimSpace(customTitle); title != "" && title != types.DefaultStyleProfileTitle {
		markers = append(markers, title)
	}
	title := strings.TrimSpace(doc.Title)
	for _, marker := range markers {
		if strings.Contains(title, marker) || strings.Contains(doc.FileName, marker) {
			return true
		}
	}
	return false
}

func displayDocTitle(doc *types.Knowledge) string {
	if t := strings.TrimSpace(doc.Title); t != "" {
		return t
	}
	if f := strings.TrimSpace(doc.FileName); f != "" {
		return f
	}
	return doc.ID
}

func truncateStyleRunes(s string, limit int) string {
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	return string(runes[:limit]) + "…"
}
