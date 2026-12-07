# 写作生成在请求内执行，画像生成进异步队列

**Status**: accepted（2026-12-07）

写作任务的正文生成在 HTTP 请求内启动 goroutine，通过 `StreamManager` 推送 SSE 事件，用流上的 `writing_stop` 事件取消；风格画像的草稿生成作为 asynq `summary` 队列任务执行，状态写 `writing_jobs` 供页面轮询。原因是正文生成是交互式、低延迟操作，而现有 worker pool 与文档解析共享容量，新增独立 pool 又会增加运维面；画像生成是低频后台操作，适合异步重试。

**Consequences**: 生成所在实例崩溃会丢失进行中的正文生成，用户需要重试；已写入 `StreamManager` 的事件仍可续读。画像生成在 Lite 模式降级为进程内同步执行器。
