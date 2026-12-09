package types

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	// DefaultStyleProfileTitle is the document title used when a knowledge
	// base does not name its own.
	DefaultStyleProfileTitle = "风格手册（自动归纳）"
	// StyleProfileManualMarker matches hand-written manuals by title or file
	// name. Generated manuals are excluded by channel instead.
	StyleProfileManualMarker = "风格手册"
	// MaxStyleProfilePromptRunes bounds a per-knowledge-base prompt. It fits a
	// full system prompt, unlike the small custom-instruction fields.
	MaxStyleProfilePromptRunes = 16000
	// MaxStyleProfileTitleRunes bounds the generated document title.
	MaxStyleProfileTitleRunes = 200
)

// DefaultStyleProfilePrompt is the deployment fallback. The YAML template in
// config/prompt_templates/generate_kb_style_profile.yaml takes precedence
// when configured; this constant keeps induction working without it.
const DefaultStyleProfilePrompt = `你是公文文风分析助手。根据提供的领导历史发文片段，归纳一份可复用的写作画像。
只输出 Markdown 正文，不要解释、不要代码围栏。

必须包含以下小节：
# {知识库名}风格手册
## 身份与场合
## 语言习惯
## 结构套路
## 篇幅与格式
## 称谓
## 常用词与忌用词
## 质量红线

规则：
- 只依据材料，不编造数据、政策、人名、机构。
- 每条判断尽量附一句不超过 30 字的原文短例。
- 材料不足以判断的小节写“待补”，不要用通用套话填充。
- 用 {{language}} 写作。`

// KnowledgeBaseStyleProfileConfig customizes style-profile induction for one
// knowledge base. Empty fields fall back to the deployment defaults, so an
// upgrade of the YAML template still reaches knowledge bases that did not
// customize anything.
type KnowledgeBaseStyleProfileConfig struct {
	// Prompt replaces the system prompt. {{language}} and the other standard
	// placeholders are rendered before the model call.
	Prompt string `yaml:"prompt,omitempty" json:"prompt,omitempty" extensions:"x-agent,x-agent-detail"`
	// Title is the document title written back to the knowledge base. It also
	// marks documents excluded from sampling.
	Title string `yaml:"title,omitempty" json:"title,omitempty" extensions:"x-agent,x-agent-detail"`
}

// Value implements driver.Valuer.
func (c KnowledgeBaseStyleProfileConfig) Value() (driver.Value, error) { return json.Marshal(c) }

// Scan implements sql.Scanner.
func (c *KnowledgeBaseStyleProfileConfig) Scan(value interface{}) error {
	return scanJSONColumn(value, c, "knowledge base style profile config")
}

// ValidateKnowledgeBaseStyleProfileConfig checks the user-authored fields of
// a nil-safe configuration.
func ValidateKnowledgeBaseStyleProfileConfig(cfg *KnowledgeBaseStyleProfileConfig) error {
	if cfg == nil {
		return nil
	}
	if n := len([]rune(cfg.Prompt)); n > MaxStyleProfilePromptRunes {
		return fmt.Errorf("style profile prompt exceeds %d characters", MaxStyleProfilePromptRunes)
	}
	if n := len([]rune(strings.TrimSpace(cfg.Title))); n > MaxStyleProfileTitleRunes {
		return fmt.Errorf("style profile title exceeds %d characters", MaxStyleProfileTitleRunes)
	}
	return nil
}
