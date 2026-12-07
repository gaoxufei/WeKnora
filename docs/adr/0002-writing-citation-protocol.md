# 写作引用复用 chunk:// 协议与请求级注册表

**Status**: accepted（2026-12-07）

写作的正文引用不新造 `[n]` 编号，而是复用问答链路的 `<ref id="chunk://N"/>` 私有协议：每节生成时创建一个 `modelcontext.Registry`，只注册本节检索到的素材，把协议提示词追加到 system prompt，流式输出经 `StreamDecoder` 展开为公开的 `<kb doc="…" chunk_id="…" kb_id="…"/>`，并保存引用快照。原因是该注册表对未知句柄 fail-closed，能直接满足“只能引用给定材料”；前端已有 `<kb/>` 渲染、引用抽屉与原文定位。

**Consequences**: 编号是每节独立分配的，不存在全篇统一编号；跨节拼接不需要重编号，因为标签按 chunk_id 定位。模型给出本节之外的编号时，标签会被删除，同时记入 `unverified`。Markdown 导出需要把 `<kb/>` 转成脚注与参考来源列表。
