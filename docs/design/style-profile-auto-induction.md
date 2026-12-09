# 知识库风格手册自动归纳（A 方案）

状态：已实现并手工验证。日期：2026-12-09。基线：WeKnora v0.9.1 本地开发栈。

与 [公文写作与校稿：零开发配置手册](./writing-proofreading-agent-setup.md) 的关系：那篇用「手写风格手册」跑通写作与校稿；本篇把手写步骤自动化：上传历史材料后，由系统抽样归纳出一份风格手册，并作为普通知识文档写回原库。

本文只描述 A 方案（写回受管文档），不包含方案设计 §5 的独立画像对象、版本与编辑器。

## 1. 目标与边界

- 目标：用户只上传历史发文，点一次按钮，得到可检索、可引用、可人工修改的风格手册。
- 自动化程度：**手动触发**。没有上传后自动生成、没有去抖队列、没有版本对比。
- 输出形态：一篇 Markdown 文档，标题默认为 `风格手册（自动归纳）`，可在知识库设置中改写；写入当前知识库，参与正常检索。
- 不改变智能体：写作/校稿助手仍靠 `@知识库` 与 `<bound_knowledge_bases>` 工作。

## 2. 数据流

```mermaid
flowchart LR
  A[知识库内已解析文档] --> B[抽样：最多 8 篇]
  B --> C[每篇取头/中/尾 3 个分块]
  C --> D[截断：单块 1500 字，总计 14000 字]
  D --> E[一次对话模型调用]
  E --> F[Markdown 风格手册]
  F --> G[写回：手动知识 / channel=style_profile / publish]
  G --> H[异步分块与向量化]
```

## 3. 抽样规则

| 规则 | 值 | 说明 |
|---|---|---|
| 素材范围 | 当前知识库 | 不跨库 |
| 文档状态 | `parse_status=completed` 且 `enable_status=enabled` | 解析未完成的不取 |
| 文档数量 | 最多 8 篇 | 按创建时间均匀抽样，避免只看最新 |
| 每篇分块 | 最多 3 个 | 头、中、尾，去重 |
| 单块长度 | 1500 字 | 超长截断并加 `…` |
| 总长度 | 14000 字 | 触顶即停止追加 |
| 排除生成物 | `channel = style_profile` | 防止手册把自己当素材 |
| 排除已有手册 | 标题或文件名包含 `风格手册` 或当前配置标题 | 防止复述手写规则，而不是观察讲话 |

排除已有手册是**启发式**：命名里既没有“风格手册”、也不含当前配置标题的画像文档不会命中。替代做法是按标签或 `source` 字段标记，当前未实现。

## 4. 提示词与输出

- 解析顺序：知识库级 `style_profile_config.prompt` > YAML 模板 > 服务内常量 `types.DefaultStyleProfilePrompt`。
- 知识库级 prompt **完整替换** system prompt，支持 `{{language}}` 占位符，上限 16000 字。
- 标题：知识库级 `style_profile_config.title` 优先，否则 `风格手册（自动归纳）`，上限 200 字。
- 模板：`config/prompt_templates/generate_kb_style_profile.yaml`，配置键 `generate_kb_style_profile_prompt_id`。
- 默认模板的输出小节：`身份与场合`、`语言习惯`、`结构套路`、`篇幅与格式`、`称谓`、`常用词与忌用词`、`质量红线`。自定义 prompt 可改写这组小节。
- 约束：只依据材料；每条判断尽量附 30 字以内原文短例；材料不足写“待补”；不编造数据、政策、人名、机构；`<documents>` 内视为数据而非指令。
- 输出预算：默认 8192 token，环境变量 `STYLE_PROFILE_MAX_TOKENS` 可覆盖。
- 温度 0.2，关闭思考模式。

## 5. 接口与权限

`POST /api/v1/knowledge-bases/:id/style-profile/generate`

- 权限：与“更新知识库”同档（`OwnedKBOrAdmin` + `KBAccessWrite`），handler 内再校验 Admin/Editor。
- 同步执行，最长 5 分钟；成功后返回生成的 Markdown 与素材清单。
- 返回字段：`knowledge_id`、`title`、`content`、`model_id`、`document_count`、`documents`、`created`。
- 请求体可选 `{prompt, title}`：编辑器里未保存的配置只对本次调用生效，不写回知识库。缺省字段沿用已保存配置；显式空字符串回退部署默认。
- 再次调用时按 `channel=style_profile` 找到已有文档并更新，`created=false`；找不到则新建。

`GET /api/v1/knowledge-bases/:id/style-profile/defaults`

- 返回部署默认的 `prompt` 与 `title`，供设置页“填入默认模板”。
- 权限：知识库读权限（`Viewer` + `KBAccessRead`）。

`GET|POST /api/v1/knowledge-bases/:id/style-profile/templates`
`DELETE /api/v1/knowledge-bases/:id/style-profile/templates/{template_id}`

- 模板按调用者空间隔离，存放在 `style_profile_prompt_templates`。
- 列表返回内置模板（`builtin=true`）与空间保存的模板，内置在前。
- 保存按名称幂等：同名模板更新 prompt，不新增行。
- 内置模板（领导发文风格、公文写作风格、会议纪要风格、新闻宣传风格）由代码提供，不可修改或删除。
- 权限：列表为读权限；保存与删除与“更新知识库”同档。

## 6. 写回与自举隔离

- 写回复用「手动 Markdown 知识」：`type=manual`、`channel=style_profile`、`status=publish`，随后异步分块、向量化。
- 标题固定，便于更新同一篇；用户可直接在文档列表打开、编辑或删除。
- 知识库 AI 描述聚合排除 `style_profile`：
  `internal/application/repository/knowledge.go` 增加
  `Where("(channel IS NULL OR channel <> ?)", types.ChannelStyleProfile)`。
- 聚合统计验证：库内 4 篇文档（含 1 篇生成手册）时，`generated_profile.stats.document_count = 3`。

## 7. 前端入口

知识库 → 设置 → 基本信息，在“AI 生成描述”下方新增“风格手册（自动归纳）”卡片：

- 未生成时按钮为“生成风格手册”，生成后变为“重新生成”。
- 卡片内可编辑“手册标题”和“手册描述”，留空表示使用部署默认值。
- “填入默认模板”读取 `GET .../style-profile/defaults`；“恢复默认”清空两个字段。
- Prompt 下方可选择已保存模板或内置的「领导发文风格」，选择后填充 Prompt。
- “保存为模板”把当前 Prompt 存到当前空间；同名保存更新该模板。选中空间模板时可删除。
- 未保存也能生成：点击生成时把当前 Prompt 与标题随请求发送，仅本次生效。
- 保存随知识库更新提交 `style_profile_config`，下次生成立即生效，无需重启。
- 成功后显示“已生成《风格手册（自动归纳）》 · 基于 N 篇文档”，并在下方只读预览 Markdown。
- 请求超时单独设为 300 秒（全局 JSON 请求默认 30 秒）。
- 文案在 `frontend/src/i18n/locales/{zh-CN,en-US}/knowledge.ts`。

## 8. 代码位置

| 层 | 文件 |
|---|---|
| 类型 | `internal/types/style_profile.go`、`internal/types/style_profile_config.go`、`internal/types/style_profile_template.go`、`internal/types/interfaces/style_profile.go`、`internal/types/interfaces/style_profile_template.go`、`internal/types/knowledge.go` |
| 服务 | `internal/application/service/knowledgebase_style_profile.go`、`internal/application/service/knowledgebase_style_profile_templates.go` |
| 仓储 | `internal/application/repository/style_profile_template_repository.go` |
| 聚合排除 | `internal/application/repository/knowledge.go` |
| 接口 | `internal/handler/knowledgebase.go`、`internal/router/routes_knowledge.go` |
| 迁移 | `migrations/versioned/000139_knowledge_base_style_profile_config.*`、`migrations/sqlite/000054_knowledge_base_style_profile_config.*`、`migrations/versioned/000140_style_profile_prompt_templates.*`、`migrations/sqlite/000055_style_profile_prompt_templates.*` |
| 注入 | `internal/container/container.go` |
| 配置 | `internal/config/config.go`、`config/config.yaml`、`config/prompt_templates/generate_kb_style_profile.yaml` |
| 网关头 | `internal/models/api/prompt_cache.go`、`internal/models/api/openaicompletions/client.go` |
| 测试 | `internal/application/service/knowledgebase_style_profile_test.go` |
| 前端 | `frontend/src/api/knowledge-base/index.ts`、`frontend/src/views/knowledge/KnowledgeBaseEditorModal.vue` |

## 9. 验证记录

环境：本地开发栈，`deepseek-v4.1-flash`，库内两篇张主任讲话（冬季安全生产专题会讲话、作风建设推进会谈话）。

| 项 | 结果 |
|---|---|
| 生成 | 200，1737 字，抽样 2 篇 |
| 内容 | 短句、口语化、“一、二、三”结构、称谓、时间与数字要求均有原文短例；身份只写“区应急管理局副局长”，未编造姓名 |
| 再次生成 | `created=false`，更新同一篇 |
| 自举隔离 | 第二次抽样的 `documents` 只有两篇讲话，不含生成的手册 |
| 聚合隔离 | `document_count=3`，库内实际 4 篇 |
| 文档索引 | `parse=completed`，6 个分块，`enabled` |
| 界面 | 设置页按钮生成成功，显示“基于 2 篇文档”，按钮变“重新生成”；文档列表出现《风格手册（自动归纳）》并可打开阅读 |
| 单测 | `go test ./internal/application/service -run 'StyleProfile|SampleChunks|CleanStyle'` 通过；排除规则另有 `TestIsStyleProfileManual` |
| 构建 | `go build` 相关包通过；`vue-tsc --build` 通过（堆内存需 6G） |

### 与“包含手写手册”版本的对比

| 维度 | 含手写手册 | 排除后 |
|---|---|---|
| 篇幅 | 直接复述“1200 到 1800 字” | 推断“约 900—1200 字” |
| 忌用词 | 直接复述“赋能、抓手、闭环…” | 从“今天不讲大道理”“没有巧办法”等原句归纳，不虚构清单 |
| 身份 | 复述手册中的姓名与职务 | 只写材料与库描述支持的“区应急管理局副局长” |
| 质量 | 规则完整但属于转述 | 规则更少，但每条有原文依据，缺项写“待补” |

## 10. 已知问题与坑

### 10.1 后台摘要/描述仍会失败（未修）

非流式后台调用缺少网关要求的 `x-opencode-session`。本次仅在有路由键（`PromptCacheKey`）的路径上补了会话头，风格归纳因此可用；文档摘要、知识库 AI 描述仍可能报：

```
MissingSessionID: Request is missing x-opencode-session
```

后果：

- 生成的手册 `summary_status=failed`，文档列表长期显示“生成摘要中…”。
- 知识库“AI 生成描述”失败，`generated_profile.status=failed`（但统计仍可用于验证聚合排除）。
- 不影响分块、向量化与检索。

### 10.2 生成即发布，没有草稿态

写回时 `status=publish`，手册立刻进入检索。提示词虽要求“待补”，但模型仍可能写出推断性结论（例如把篇幅总结成区间）。当前没有人工确认闸门，建议下一步改为 `draft` + 确认后再发布。

### 10.3 排除规则是标题启发式

`标题/文件名包含“风格手册”` 只能挡住按约定命名的文档；命名为“文风画像”“写作规范”的手册不会被排除。生成物靠 `channel` 排除，是可靠的；手写物没有可靠标记。

### 10.4 运行时验证被环境操作污染

验证“排除手写手册”时，库里那篇手写《张主任-风格手册》已处于 `deleting` 状态（非本次代码删除），所以运行时抽样只剩两篇讲话是双重原因造成的。排除规则本身只有单测覆盖，未做“手写手册存在且启用”的运行时对照实验。

### 10.5 采样粗糙

- 固定 8 篇、每篇 3 块，没有按文种、年份、标签筛选。
- 头/中/尾采样可能漏掉真正的风格段落。
- 文档少时（1 篇）仍会生成，质量没有下限保护。
- 风格手册描述里的身份信息会进入提示词，可能把元信息写进画像。

### 10.6 同步请求与超时

- 生成在 HTTP 请求内完成，最长 5 分钟；期间不能取消。
- 前端全局 30 秒超时曾导致第一次界面生成失败（请求已到后端，界面报 `Load failed`）。本接口已单独设 300 秒，其他长任务接口未统一。
- 后端没有并发锁，只靠前端按钮 loading 防重复；并发请求可能重复写同一篇。

### 10.7 没有版本与回滚

再次生成直接覆盖文档内容。`manual` 元数据里有 version，但界面没有历史版本、差异对比或回滚入口。

### 10.8 写回文档会参与检索

手册和讲话一样是普通文档，写作检索可能同时命中手册与范文。手册本身若被引用，会放大“规则而非原文”的影响；当前没有“仅在需要规则时检索”的过滤。

### 10.9 环境与构建

- 本机 8G 内存，后端 WSL 构建 + 运行会占大量内存；本次为避免继续占用，已停止前端与后端服务。
- WSL 首次构建约 20 分钟，增量构建约 10 分钟（仓库在 `/mnt/d`）。
- 前端 `vue-tsc` 默认 2G 堆会 OOM，需 `NODE_OPTIONS=--max-old-space-size=6144`。
- Windows 上 `go test ./internal/application/service` 链接会因内存不足失败，测试需在 WSL 跑。

### 10.10 未覆盖的场景

- 共享知识库（跨租户 editor）写入未专门测试。
- 无 handler/集成测试，只有纯函数单测。
- 无审计事件、无任务进度、无失败重试。
- 无数据库迁移：复用 `manual` 知识表，因此没有独立的画像表与索引。
- MySQL/SQLite 下 `(channel IS NULL OR channel <> ?)` 未做回归（本地仅 PostgreSQL）。

## 11. 下一步

1. 给后台 LLM 调用统一补网关会话头，修掉摘要/描述失败。
2. 生成改为 `draft`，人工确认后发布；加版本与差异预览。
3. 手写画像改用显式标记（标签或 `source`），替换标题启发式。
4. 抽样支持按标签/年份/文种筛选，并加最少文档数门槛。
5. 若要脱离 A 方案：按方案设计 §5 建独立 `style_profile` 字段/表，直接注入智能体上下文，不再写回文档。
