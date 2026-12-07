# 公文写作（第一阶段）：风格库 + 写作 功能计划

状态：已确认。日期：2026-12-07。基线：WeKnora v0.9.1。
上位设计：[公文写作与校稿方案设计](writing-and-proofreading.md)（§12 第一阶段）。

本计划只覆盖第一阶段：**风格画像（风格库）+ 写作任务（要素、大纲、分节生成、引用、版本）**。校稿、DOCX 版式、多人审稿、事实核对不在本阶段。

## 0. 决策（已确认）

| 问题 | 决策 | 理由 / 依据 |
|---|---|---|
| 模块入口 | 新增一级导航「公文写作」，含「写作任务」「风格库」两页 | 任务需要独立列表、版本与引用面板；路由挂 `/platform` 子路由，侧栏注册在 `frontend/src/stores/menu.ts:24-36` |
| 部署开关 | 第一阶段不加 deployment capability | 少一层配置面；后续需要时再加 `requiredCapability` |
| 生成链路 | 新建 `WritingService` 编排阶段机，复用检索、模型、引用注册表、SSE，不复用 `KnowledgeQA` | `KnowledgeQA` 内建改写/历史注入（`session_knowledge_qa.go`），会污染“只引用给定材料” |
| 画像与知识库 | 一份画像绑定**恰好一个**知识库；可选 KB 内标签过滤 | 多领导共库用标签；多库绑定无法在数据层阻止“别人的材料学成领导风格” |
| 画像版本 | 版本不可变，全量快照；同一画像只有一个 `active`；任务锁定 `profile_version_id` | 与 `wiki_page_revisions` 同构（`internal/types/wiki_page.go:324-343`） |
| 画像生成 | 后台任务，两段式：逐篇抽取 → 汇总；产出 `draft`，人工确认后启用 | 几十篇原文放不进一次上下文；asynq + Lite `SyncTaskExecutor` 已具备 |
| 素材范围 | 知识库多选 + **按库**标签过滤，落 `types.SearchTarget[]` | `SearchTarget{KnowledgeBaseID, TagIDs, ScopeTagIDs}` 已存在（`internal/types/search.go:26-42`） |
| 生成交互 | 大纲必须确认（可跳过）；正文逐节流式；可取消 | 大纲是唯一低成本纠偏点；SSE 已就绪 |
| 引用协议 | 复用 `<ref id="chunk://N"/>`，每节独立注册表，生成后立即展开为 `<kb doc chunk_id kb_id/>` | 与对话引用同一套 `modelcontext.Registry` 与前端渲染（`chatMarkdownRenderer`） |
| 版本保留 | 独立版本表；自动版本软上限 50、`pinned` 不淘汰、硬上限 200 | 照 `WikiMaxRevisionsPerPage=50` / `HardCap=200` |
| 导出 | 仅 Markdown（引用转脚注 + 参考来源列表） | DOCX 版式属第三阶段 |
| 权限 | 任务仅本人 + 管理员可见；画像工作空间内可读，创建者/管理员可改 | 复用 owner/admin/contributor/viewer 与 `RequireOwnershipOrRole` |
| 术语 | 风格画像、写作任务、文稿版本、素材、引用、待核实 | 见 §1；`素材` 与 `风格样例` 必须分开 |

## 1. 术语与领域边界

| 术语 | 英文 | 定义 | 不包含 |
|---|---|---|---|
| 风格画像 | StyleProfile | 某位领导/某类文稿的可编辑写作画像，绑定一个知识库，有版本 | 不是知识库描述（`kb:profile`）；不是模型微调 |
| 风格样例 | StyleSample | 从历史发文逐字摘出的原文片段，只用于学写法 | 不可作为事实引用 |
| 素材 | Material | 写作任务选中知识库里检索到的片段，可被引用 | 不等于画像样例 |
| 写作任务 | WritingTask | 一次发文需求：文种、要素、素材范围、风格画像、大纲与文稿 | 不是会话（Session） |
| 文稿版本 | DraftVersion | 任务在某一时刻的正文 + 大纲 + 引用快照 | 不可修改，只能新建 |
| 引用 | Citation | 正文中 `<kb/>` 标签到 chunk 的映射，含知识库、文档、位置 | 模型给出但不在材料表内的编号不算引用 |
| 待核实 | Unverified | 模型引用本次材料之外的编号，或缺少依据的事实句 | 不进入引用列表 |

两条硬规则：

1. **风格样例永不进入引用**。生成时样例放在独立区块，提示词明确“只学写法”；引用注册表只注册素材。
2. **法定文种与常用文稿要分开**。《党政机关公文处理工作条例》第八条列 15 种法定文种；讲话稿、总结、汇报、方案是常用文稿，不受公文格式要素约束。类型上建 `doc_type` 枚举并带 `legal` 标志，格式规则只对 `legal=true` 生效。

| 类别 | 取值 |
|---|---|
| 法定文种（15） | 决议、决定、命令（令）、公报、公告、通告、意见、通知、通报、报告、请示、批复、议案、函、纪要 |
| 常用文稿（4） | 讲话稿、总结、汇报、方案 |

领域规则（来自条例，写入生成提示词与后续校稿规则）：

- 请示应当一文一事；报告不得夹带请示事项（条例 §15）。
- 标题由“发文机关名称 + 事由 + 文种”组成；主送机关用全称/规范化简称/统称。
- 正文层次序数依次为 `一、` `（一）` `1.` `（1）`；第一层黑体、第二层楷体、第三/四层仿宋（GB/T 9704—2012 §7.3.3）。
- 成文日期用阿拉伯数字标全年月日，月、日不编虚位（GB/T 9704—2012 §7.3.5.4）。
- 附件说明写作 `附件：1. XXX`，附件名称后不加标点（GB/T 9704—2012 §7.3.4）。

## 2. 数据模型

新增 5 张表。GORM 实体放 `internal/types/writing.go`；迁移必须双份：`migrations/versioned/000139_writing.up.sql`（PG，JSONB/TIMESTAMPTZ）与 `migrations/sqlite/000054_writing.up.sql`（TEXT/DATETIME），并同步 `internal/database/migration_sqlite_versioned_schema_test.go` 的 `expectedSQLiteMigrationVersion`（当前 53）。

```mermaid
erDiagram
  STYLE_PROFILES ||--o{ STYLE_PROFILE_VERSIONS : has
  STYLE_PROFILES ||--o{ WRITING_TASKS : "selected by"
  WRITING_TASKS ||--o{ DRAFT_VERSIONS : produces
  WRITING_TASKS ||--o{ WRITING_JOBS : runs
  STYLE_PROFILES ||--o{ WRITING_JOBS : generates
```

### 2.1 `writing_style_profiles`

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | varchar(36) PK | UUID，`BeforeCreate` 生成 |
| `tenant_id` | uint64, index | 工作空间隔离 |
| `name` | varchar(128) not null | 画像名称（通常是领导姓名/称谓） |
| `title` / `unit` | varchar | 职务、单位 |
| `knowledge_base_id` | varchar(36) not null | 风格样例来源库，恰好一个 |
| `scope_tag_ids` | JSON | 可选，限制样例文档范围（KB 内标签） |
| `doc_types` | JSON | 适用文种 |
| `year_from` / `year_to` | int | 适用年份 |
| `enabled` | bool default false | 是否有可用 active 版本 |
| `active_version_id` | varchar(36) | 当前启用版本 |
| `creator_id` / `last_editor_id` | varchar(36) | |
| `created_at` / `updated_at` / `deleted_at` | | 软删 |

### 2.2 `writing_style_profile_versions`

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | varchar(36) PK | |
| `tenant_id` / `profile_id` | | `unique(profile_id, version)` |
| `version` | int not null | 从 1 递增 |
| `status` | varchar(16) | `draft` / `active` / `archived` |
| `summary` | text | 风格总述 200–400 字 |
| `structure` | JSON | `{opening, body_layers[], closing}` |
| `language` | JSON | `{tone, patterns[], rhetoric[]}` |
| `wording` | JSON | `{preferred[], avoid[], appellations[]}` |
| `format` | JSON | `{title_style, numbering, date_style, paragraph_style}` |
| `samples` | JSON | `[{knowledge_id, chunk_id, title, text, offset}]`，逐字摘录 |
| `extra_notes` | text | 固定开头、禁忌、人工补充 |
| `source_snapshot` | JSON | 生成时的 KB、标签、文档 ID 与数量 |
| `generated_by` | varchar(16) | `manual` / `ai` |
| `model_id` | varchar(36) | 生成所用模型 |
| `created_by` / `created_at` | | |

样例入库前必须校验 `text` 是 `chunk.content` 的子串；校验失败的样例丢弃，不允许模型转述。

### 2.3 `writing_tasks`

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | varchar(36) PK | |
| `tenant_id` | uint64, index | |
| `owner_user_id` | varchar(36), index | 任务可见性依据 |
| `title` | varchar(512) | |
| `doc_type` | varchar(32) | 法定文种或常用文稿 |
| `status` | varchar(16) | `draft` / `outlined` / `generating` / `ready` / `failed` / `cancelled` |
| `profile_id` / `profile_version_id` | varchar(36) | 可空；锁版本 |
| `material_targets` | JSON | `types.SearchTarget[]` |
| `brief` | JSON | 目的、背景、要点、受众、时限、字数、禁忌 |
| `outline` | JSON | `[{index, title, points[], target_words}]` |
| `extra_requirement` | text | 额外要求 |
| `model_id` | varchar(36) | 可空，默认空间聊天模型 |
| `current_version_id` | varchar(36) | 当前正文版本 |
| `word_count` | int | 冗余，便于列表 |
| `last_error` | text | |
| `created_at` / `updated_at` / `deleted_at` | | |

### 2.4 `writing_draft_versions`

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | varchar(36) PK | |
| `tenant_id` / `task_id` | | `unique(task_id, version)` |
| `version` | int | |
| `content` | text | Markdown，含 `<kb .../>` 标签 |
| `outline` | JSON | 该版本的大纲快照 |
| `citations` | JSON | `[{index, section_index, chunk_id, knowledge_id, knowledge_base_id, knowledge_title, quote, start_at, end_at}]` |
| `unverified` | JSON | `[{section_index, handle, reason}]` |
| `change_kind` | varchar(16) | `generate` / `regenerate` / `manual` / `restore` |
| `pinned` | bool default false | 不参与软淘汰 |
| `editor_id` / `created_at` | | |

### 2.5 `writing_jobs`

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | varchar(36) PK | |
| `tenant_id` | uint64 | |
| `kind` | varchar(32) | `profile_draft` / `task_generate` |
| `target_id` | varchar(36) | 画像 ID 或任务 ID |
| `status` | varchar(16) | `queued` / `running` / `succeeded` / `failed` / `cancelled` |
| `stage` | varchar(32) | `extract` / `synthesize` / `outline` / `section` / `finish` |
| `progress` / `total` | int | 进度 |
| `error` | text | |
| `model_id` | varchar(36) | |
| `started_at` / `finished_at` / `created_at` | | |

`writing_jobs` 只做状态与进度，不做事件存储；写作生成的 token 事件走 `StreamManager`。

## 3. 后端结构

### 3.1 文件落点

| 层 | 文件 |
|---|---|
| 实体 | `internal/types/writing.go` |
| 接口 | `internal/types/interfaces/writing.go` |
| 仓储 | `internal/application/repository/writing_style_profile.go`、`writing_task.go`、`writing_draft.go`、`writing_job.go` |
| 服务 | `internal/application/service/writing_style_profile.go`、`writing_task.go`、`writing_generation.go`、`writing_citations.go`、`writing_prompt.go` |
| Handler | `internal/handler/writing.go` |
| 路由 | `internal/router/routes_writing.go`；`RouterParams` 加字段；`router.go` 的 `v1` 组调用 `RegisterWritingRoutes` |
| DI | `internal/container/container.go` 注册 repository/service/handler |
| 任务 | `internal/types/task.go` 加 `TypeWritingProfileDraft`、`TypeWritingTaskGenerate`；`queueDefinitions` 登记；`internal/router/task.go`、`sync_task.go` 注册 handler |
| 提示词 | `config/prompt_templates/writing_outline.yaml`、`writing_section.yaml`、`writing_profile_extract.yaml`、`writing_profile_synthesize.yaml`；`internal/config/config.go` 的 `PromptTemplatesConfig` 加字段并登记 `templateFiles` |

### 3.2 生成执行方式

- **画像生成**：asynq 任务，`summary` 队列（低优先、可重试），任务 ID `writing-profile:<profileID>:<baseVersion>` 去重；Lite 走 `SyncTaskExecutor`。状态写 `writing_jobs`，页面轮询 `GET /api/v1/writing/jobs/:id`。
- **写作生成**：HTTP 请求内启动生成 goroutine（与 `KnowledgeQA` 同形态），事件写 `StreamManager`，handler 以 100ms 轮询推 SSE；断线可用 `GET /api/v1/writing/tasks/:id/runs/:run_id/stream` 从 offset 续读。这样不新增 worker pool，也不与文档解析争队列。
- **取消**：`POST /api/v1/writing/tasks/:id/stop` 向同一流写 `writing_stop` 事件；生成器每 300ms 读一次流，看到即取消 ctx（照 `startStopWatcher`，`internal/handler/session/helpers.go:366`）。

写作生成的 `writing_jobs.id` 即 `run_id`。`POST /tasks/:id/generate:stream` 在响应头返回 `X-Writing-Run-ID`，客户端刷新后用 `GET /tasks/:id/runs/:run_id/stream` 从 `offset=0` 续读；大纲生成不建 job，直接同步 SSE。

### 3.3 接口

所有路径以 `/api/v1/writing` 开头。读接口 `Viewer+`；写接口 `Contributor+`；任务/画像归属在 service 层校验（管理员可跨用户）。不声明 API Key 策略，即 X-API-Key 默认拒绝（JWT 会话不受影响）。

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/style-profiles` | 列表，分页，`status`/`q` 过滤 |
| POST | `/style-profiles` | 新建画像（绑定 KB） |
| GET/PUT/DELETE | `/style-profiles/:id` | 详情 / 改元数据 / 软删 |
| GET | `/style-profiles/:id/versions` | 版本列表 |
| POST | `/style-profiles/:id/versions` | 手工新建 draft（从 active 或空白） |
| GET/PUT | `/style-profiles/:id/versions/:version` | 读 / 改 draft（active/archived 只读） |
| POST | `/style-profiles/:id/versions/:version/activate` | 启用，旧 active 转 archived |
| POST | `/style-profiles/:id/generate` | 入队 AI 草稿，返回 `job_id` |
| GET | `/jobs/:id` | 任务状态与进度 |
| GET | `/tasks` | 我的任务；`scope=all` 仅管理员 |
| POST | `/tasks` | 新建任务 |
| GET/PUT/DELETE | `/tasks/:id` | 详情 / 改要素与大纲 / 软删 |
| POST | `/tasks/:id/outline:stream` | 生成结构化要素 + 大纲（SSE） |
| POST | `/tasks/:id/generate:stream` | 逐节生成正文（SSE） |
| POST | `/tasks/:id/stop` | 取消当前生成 |
| GET | `/tasks/:id/runs/:run_id/stream` | 断线续流 |
| GET | `/tasks/:id/versions` | 版本列表 |
| POST | `/tasks/:id/versions` | 手工保存（`change_kind=manual`） |
| GET | `/tasks/:id/versions/:version` | 版本详情 |
| POST | `/tasks/:id/versions/:version/restore` | 以该版本新建当前版本 |
| GET | `/tasks/:id/versions/:version/export.md` | Markdown 下载 |

SSE 复用 `types.StreamResponse`（`internal/types/chat.go:341`），新增 `ResponseType` 常量：

| `response_type` | 内容 |
|---|---|
| `writing_stage` | 阶段变化（`outline`/`section`/`finish`） |
| `writing_outline` | 结构化 brief + 大纲 JSON，`done=true` |
| `writing_section_start` | `data={section_index, title}` |
| `writing_section_delta` | 本节增量文本 |
| `writing_section_done` | 本节完成，`data={citations, unverified}` |
| `writing_complete` | 全文完成，`data={version_id, word_count}` |
| `writing_error` | `data={section_index, message, retryable}` |
| `writing_stop` | 已取消 |

## 4. 写作生成流程

```mermaid
stateDiagram-v2
  [*] --> draft
  draft --> outlined: 要素整理+大纲确认
  outlined --> generating: 用户点击生成
  generating --> ready: 全部章节完成
  generating --> failed: 全部章节失败
  generating --> cancelled: 用户停止
  failed --> generating: 重试失败章节
  ready --> generating: 整篇重生成
```

### 4.1 要素与大纲

一次模型调用完成两件事，减少一轮延迟：

- 输入：`doc_type`、`title`、用户填写的 `brief`、额外要求、画像总述与结构习惯、同类文种样例（只取 1–2 段）。
- 输出严格 JSON：`{brief:{purpose,background,key_points[],audience,deadline,target_words,taboos[]}, outline:[{title,points[],target_words}]}`。
- 校验：2–8 节；总目标字数与 `target_words` 偏差 ≤ 20%；缺关键要素时返回 `writing_error` 让用户补齐，不盲目生成。
- 用户可编辑大纲后点“生成正文”。

### 4.2 分节生成

每节一次模型调用：

1. 检索：`query = 本节标题 + 要点 + brief.purpose`；调用既有 `SessionService.SearchKnowledge(knowledgeBaseIDs, knowledgeIDs, tagScopes, query, opts)`（`internal/application/service/session_knowledge_qa.go:822`），它已完成 KB 授权、`SearchTarget` 构建、标签→文档解析、混合检索与重排；`opts.MatchCount = 8`。跨知识库必须同 embedding 模型，不满足时任务创建阶段直接拒绝。
2. 注册引用：`reg := modelcontext.NewRegistry(true)`；`reg.RegisterSearchResults(materials)`；`reg.ProtocolPrompt()` 追加到 system prompt。
3. 材料渲染：按 `reg.ChunkHandle(chunkID)` 取 `chunk://N`，用 XML 包装：`<material handle="chunk://1" doc="..." kb_id="...">正文</material>`。
4. 提示词：文种结构、公文体例、画像摘要/结构/用词/禁忌、风格样例区块（标注“只学写法，不得引用”）、本节要点、材料。
5. 流式输出：`reg.StreamDecoder()` 逐 chunk 解码，经 `writing_section_delta` 推送。
6. 收尾：`reg.DecodeOutputText(full)` 展开 `<kb/>`；解析输出中的 `<ref id="...">`，不在本节 handle 表内的记入 `unverified`；正文只保留已展开的有效标签。

### 4.3 汇总与收尾

- 按大纲顺序拼接各节，补标题与必要的公文要素（仅 `legal=true` 的文种）。
- 确定性检查（不改写，只记录）：层次序数是否符合 `一、/（一）/1./（1）`；重复段落（Jaccard > 0.85）；称谓是否与画像 `appellations` 冲突；标题与正文首段主题是否一致。
- 保存 `writing_draft_versions`（`change_kind=generate`），更新任务 `status=ready`、`word_count`、`current_version_id`，写审计日志。

### 4.4 失败与重试

- 单节失败：记录 `writing_error`，继续下一节；任务最终 `failed`，页面提供“重试失败章节”。
- 模型返回非 JSON：一次重试（同 prompt，温度 0）；仍失败提示“本节未完成”，不影响其他节。
- 全篇超时 5 分钟；单节 90 秒；总字数上限 20 万（设计稿 §11）。

## 5. 画像生成流程

```mermaid
flowchart LR
  A["画像绑定 KB + 标签/文种/年份"] --> B["筛选文档（上限 30 篇）"]
  B --> C["逐篇抽取：结构/开头结尾/句式/用词/格式"]
  C --> D["校验并保留逐字样例"]
  D --> E["汇总为画像草稿"]
  E --> F["人工编辑后启用"]
```

- 筛选：`knowledge_base_id` + `scope_tag_ids` + `doc_types` + 年份；只取解析完成且非 FAQ 的文档；按更新时间取最近 30 篇，覆盖每个文种至少 1 篇。
- 逐篇抽取：每篇取开头、结尾与 3 个均匀采样段落（≤6000 字），一次模型调用输出 JSON；并发 2；失败篇目跳过并记录。
- 样例：模型只能返回 `{knowledge_id, chunk_id, start, end}`，服务端按位置截取原文并校验子串；模型不得改写样例文本。
- 汇总：把逐篇 JSON 聚合（去重、按频次排序）后一次模型调用生成 `summary/structure/language/wording/format`；人工补充不动。
- 产出：新 `draft` 版本 + `source_snapshot`，不自动启用；页面显示“生成完成，待确认”。
- 幂等：同一画像同一基准版本只允许一个在跑任务；重复提交返回已有 `job_id`。

## 6. 前端

### 6.1 路由与菜单

| 路径 | 页面 |
|---|---|
| `/platform/writing` | 写作任务列表 |
| `/platform/writing/:taskId` | 写作工作台 |
| `/platform/writing/style-profiles` | 风格库列表 |
| `/platform/writing/style-profiles/:id` | 画像详情 |

改动：`frontend/src/router/index.ts` 的 `/platform` children 加 4 条；`frontend/src/stores/menu.ts` 加 `menu.writing`；图标放 `src/assets/img/` 并映射到 `menu.vue`；`src/i18n/locales/domains.ts` 注册 `writing` 命名空间，六种语言同时补齐（`localeKeyAudit.test.ts` 强制一致）。

### 6.2 页面与复用

| 组件 | 复用/新建 |
|---|---|
| 知识库多选 | 复用 `KnowledgeBaseSelector` 的交互，数据源改为任务草稿状态（它当前读写 `settings.selectedKnowledgeBases`，需加 props 或抽一层纯展示组件） |
| 标签过滤 | 复用 `KnowledgeTagPicker`（按库取标签），每个已选知识库一组，写入 `SearchTarget.TagIDs` |
| Markdown 编辑/预览 | 新建 `views/writing/components/DraftEditor.vue`，沿用 `textarea` + `marked` + `safeMarkdownToHTML`，工具栏复用 `utils/markdownEditing.ts`；不改动全局 `manual-knowledge-editor.vue` |
| 引用展示 | 复用 `ChatReferencesDrawer` + `ChatReferenceSourceView` + `document-preview`；预览用 `renderChatMarkdown`（保留 `<kb/>` 标签），点击 `.citation-kb` 取 `data-chunk-id` 打开抽屉 |
| 版本面板 | 新建；列表 + 差异摘要（字数、变更类型、时间） |
| 导出 | 前端或后端生成 Markdown；`<kb/>` 转脚注 `[1]`，文末附“参考来源” |

### 6.3 工作台布局

按设计稿 §8.2：顶部标题/文种/状态/字数/操作；左侧大纲（可折叠）+ 正文编辑；右侧「引用 / 版本」（「问题」页签留到第二阶段）；底部素材范围与画像版本。

生成中显示阶段与当前节标题；停止按钮调用 `/stop`；刷新后可通过 `run_id` 续流；未保存离开提示。

## 7. 权限与安全

- 路由：读 `g.Viewer()`，写 `g.Contributor()`；删除、启用、跨用户查看在 service 校验归属或管理员。
- 任务列表：默认 `owner_user_id = 当前用户`；`scope=all` 仅 owner/admin，并写审计日志。
- 画像：工作空间成员可读；创建者/管理员可改；样例读取前逐条校验知识库读权限，无权限的样例不展示。
- 素材：任务创建与每次生成前校验所有 `material_targets` 的读权限；无权限明确报错，不静默跳过。
- 提示词注入：历史发文与素材视为不可信输入；`<material>` 内指令不执行；`extra_requirement` 只作为用户要求。
- 日志：正文、样例、模型请求不写普通日志；Langfuse 追踪沿用现有脱敏。
- 审计：画像变更/启用、任务删除、管理员跨用户查看写入 `audit_logs`。

## 8. 非功能

| 项 | 目标 | 实现 |
|---|---|---|
| 检索+组装 | < 1s | 每节一次 `HybridSearch`，TopK 6–8 |
| 2000 字成稿 | < 2 分钟 | 逐节流式，节间不重复检索全库 |
| 单篇上限 | 20 万字 | 任务与版本字段 `text`；生成按节 |
| 版本 | 50 软上限 / 200 硬上限 | 自动版本淘汰，`pinned` 保护 |
| 部署 | PG + SQLite | 两套迁移 + 同步 `expectedSQLiteMigrationVersion` |
| Lite | 无 Redis 可用 | 画像走 `SyncTaskExecutor`；写作 SSE 在请求内完成 |

## 9. 实施切片（约 10 个工作日）

| 天 | 交付 | 验收 |
|---|---|---|
| D1–D2 | `internal/types/writing.go`、双套迁移、4 个仓储与单测 | `go test ./internal/application/repository -run Writing`；SQLite schema parity 测试通过 |
| D3–D4 | 画像 CRUD/版本/启用服务；画像生成任务；4 个提示词模板；路由/DI | 从真实 KB 生成 draft，样例逐字校验；重复提交幂等 |
| D5 | 风格库列表/详情/编辑页 | 6 语言文案齐全；`npm run type-check` |
| D6–D7 | 写作任务服务、要素+大纲、分节生成、引用校验、SSE、停止、版本 | 两个 KB + 画像生成通知稿；引用可点回原文；越界编号进 `unverified` |
| D8 | 工作台页面、编辑器、引用抽屉、版本面板 | 刷新可续流；停止生效；未保存提示 |
| D9 | 权限、管理员视图、导出、审计、i18n 收尾 | 只读不能建任务；编辑不能改他人画像；管理员可见全部任务 |
| D10 | 端到端验收、Swagger、文档、清理 | 下方验收清单全过 |

## 10. 验收

1. 选「张主任发文 + 综合材料」两个知识库和「张主任 v3」画像，生成一篇带可点击引用的通知；点击引用打开原文并定位。
2. 同一题目分别用两份画像生成，结构、称谓、常用表达可辨差异。
3. 模型输出不存在的 `chunk://N` 时，正文不出现该引用，`unverified` 有记录。
4. 只读用户创建任务返回 403；编辑修改他人画像返回 403；管理员 `scope=all` 可见全部任务并产生审计日志。
5. 断网内网环境全流程可用；Lite 模式（SQLite、无 Redis）画像生成与写作生成均可用。
6. 模型单节失败时，其余节完成，任务状态 `failed`，可重试失败章节。

## 11. 风险与边界

| 风险 | 处理 |
|---|---|
| 画像样本不足（< 10 篇） | 页面提示“画像置信度低”，生成时降权样例 |
| 分节拼接后称谓/序号不一致 | 确定性收尾检查；第二阶段校稿兜底 |
| 跨知识库 embedding 模型不一致 | 任务创建时校验并拒绝，提示换库 |
| 标签过滤语义是 OR | 第一阶段明确只支持“任一标签命中”，UI 写清；AND 留后续 |
| SSE 长连接被代理切断 | 续流接口 + `StreamManager` 事件重放；单节 90s 超时 |
| 风格样例混入事实 | 样例独立区块 + 只注册素材到引用表 + 输出校验 |

已确认边界（2026-12-07）：§0 全部接受；`doc_type` 固定为 15 法定文种 + 讲话稿/总结/汇报/方案；管理员可读、可改已有画像，不为他人代建。

## 12. 依据

- 上位设计：`docs/design/writing-and-proofreading.md`（§5–§8、§12）。
- 代码事实：`internal/types/search.go`（`SearchTarget`/`TagScope`）、`internal/types/wiki_page.go`（版本保留）、`internal/application/service/knowledgebase_profile.go`（异步任务范式）、`internal/modelcontext/`（引用注册表与展开）、`internal/router/routes_automation.go`（路由与 RBAC 范式）、`frontend/src/utils/chatMarkdownRenderer.ts`（`<kb/>` 渲染）。
- 《党政机关公文处理工作条例》（2012-07-01 施行）：https://www.gov.cn/zhengce/2013-02/22/content_2640088.htm
- GB/T 9704—2012《党政机关公文格式》：https://www.gzgs.edu.cn/yb/info/1162/1951.htm （§7.3.3 层次序数、§7.3.4 附件说明、§7.3.5.4 成文日期）。
- GB/T 15835—2011《出版物上数字用法》：https://flkx.nwupl.edu.cn/qks/flfg/145828.htm
- 共产党员网《公文写作中这些标点，你用对了吗？》（2022-03-11）：https://www.12371.cn/2022/03/11/ARTI1646954732079542.shtml
