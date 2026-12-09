package types

import "errors"

// Errors surfaced by knowledge-base style profile generation.
var (
	// ErrStyleProfileUnsupported is returned for knowledge bases that cannot
	// hold documents (FAQ, temporary, ...).
	ErrStyleProfileUnsupported = errors.New("knowledge base type does not support a style profile")
	// ErrStyleProfileNoMaterial is returned when no parsed, enabled document
	// remains to induce a style from.
	ErrStyleProfileNoMaterial = errors.New("no parsed documents available for style induction")
	// ErrStyleProfileModelNotConfigured is returned when the knowledge base
	// names no chat model for the induction call.
	ErrStyleProfileModelNotConfigured = errors.New("no chat model configured for style profile generation")
	// ErrStyleProfileEmptyOutput is returned when the model produces no usable
	// Markdown.
	ErrStyleProfileEmptyOutput = errors.New("style profile model returned no content")
)

// StyleProfileResult is returned by a synchronous style profile generation.
// It carries the Markdown that was written back as a knowledge document and
// the documents the induction sampled, so a caller can judge coverage.
type StyleProfileResult struct {
	// KnowledgeID is the generated document that holds the profile. It is
	// reused on regeneration instead of creating a new document per run.
	KnowledgeID string `json:"knowledge_id"`
	// Title is the generated document title.
	Title string `json:"title"`
	// Content is the generated Markdown.
	Content string `json:"content"`
	// ModelID records which chat model produced the profile.
	ModelID string `json:"model_id"`
	// DocumentCount is how many source documents were sampled.
	DocumentCount int `json:"document_count"`
	// Documents lists the sampled document titles.
	Documents []string `json:"documents"`
	// Created reports whether a new document was created (false = updated).
	Created bool `json:"created"`
}
