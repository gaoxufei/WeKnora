# AGENTS.md

本机开发环境：代码仓库由 Windows 与 WSL2 共用，运行环境按组件划分。改动任何服务前先确认自己处在哪一侧。

## 环境拓扑

| 组件 | 运行位置 | 启动方式 | 端口 |
|---|---|---|---|
| 前端 `frontend/`（Vue 3 + Vite） | **Windows 宿主** | `cd frontend && npm run dev` | 5173（`host: true`） |
| 后端 `cmd/server`（Go） | **WSL2**（`go run`，非容器） | `bash scripts/dev.sh app`，或 `make run` | 8080 |
| PostgreSQL（paradedb pg17） | WSL2 内 Docker | `docker-compose.dev.yml` | 5432 |
| Redis | WSL2 内 Docker | 同上 | 6379 |
| docreader | WSL2 内 Docker | 同上 | 50051 |
| Langfuse 栈（web/worker/clickhouse/minio） | WSL2 内 Docker | 同上，默认启用 | 3000 / 8123 / 9100 |
| MinIO、Qdrant、Neo4j、Dex 等 | WSL2 内 Docker | 同上，按需 profile | — |

WSL 发行版：`Ubuntu-24.04`（WSL2）。Docker、Docker Compose、Go 均只装在 WSL 侧；Windows 侧只有 Node/npm。

路径对应同一份工作区：

- Windows：`D:\Code\COMPANY\WeKnora`
- WSL：`/mnt/d/Code/COMPANY/WeKnora`

## 命令前缀约定

- 涉及 `go`、`make`、`docker`、`docker compose`、`bash scripts/*`：在 WSL 执行。

  ```bash
  wsl.exe -d Ubuntu-24.04 --exec bash -lic "cd /mnt/d/Code/COMPANY/WeKnora && <command>"
  ```

  用 `--exec bash -lic`（登录交互 shell，才能加载 `.bashrc` 里的 Go PATH：`~/sdk/go1.26.1/bin`）。不要用 `wsl.exe -- bash -lc '...'`：引号在参数重建时会丢失，`$var` 展开异常。

- 涉及 `npm`、`npm run dev`、前端测试：在 Windows 执行（当前目录即仓库根）。WSL 里虽然有 nvm 的 node/pnpm，但前端按 Windows 侧运行。

## 本地配置与网络边界

- `.env` 已被 git 忽略，其中 `DB_HOST=postgres`、`REDIS_ADDR=redis:6379`、`DOCREADER_ADDR=docreader:50051`、`MINIO_ENDPOINT=minio:9000` 是 **Docker 网络内的服务名**。
- 后端跑在 WSL2 宿主（非容器）时不能用这些名字。`scripts/dev.sh app` 会自动把上述地址覆盖为 `127.0.0.1:<映射端口>`，并把 `LOCAL_STORAGE_BASE_DIR` 指向仓库内 `.local-data/files`。手工 `go run ./cmd/server` 时必须自己 export 这些覆盖值。
- Docker 端口通过 `ports:` 发布到 WSL 的 `0.0.0.0`，Windows 的 `localhost` 可直接访问 WSL2 端口，因此 Vite 默认代理 `http://localhost:8080` 无需修改（覆盖变量：`VITE_DEV_PROXY_TARGET`）。
- 本地开发容器名带 `-dev` 后缀（如 `WeKnora-postgres-dev`），由 `docker-compose.dev.yml` 定义；不要用 `docker-compose.yml`（整栈镜像）做本地开发。
- 后端要求 `CGO_ENABLED=1`（anydoc 链接），`dev.sh` 会检查。

## 常用命令（WSL）

```bash
bash scripts/dev.sh start      # 启动 postgres/redis/docreader/langfuse
bash scripts/dev.sh app        # 启动后端（有 air 则热重载，否则 go run）
bash scripts/dev.sh status     # 容器 + 后端状态
bash scripts/dev.sh stop       # 停止基础设施
docker compose -f docker-compose.dev.yml ps
go test ./...                  # 或 make test
```

## 注意事项

- 仓库位于 `/mnt/d`（drvfs），Go 构建与 `air` 文件监听比 Linux 原生文件系统慢；不要为此把仓库复制到 WSL 内部——两端共享同一份文件是刻意的。
- `scripts/dev.sh frontend` 走的是 WSL 内的 bun/npm，不是本机约定的前端运行位置；默认用 Windows 侧 `npm run dev`。
- Windows 侧 `core.autocrlf=true`，`.gitattributes` 对 `*.go`、`*.sh` 等强制 `eol=lf`；不要对源码批量转换行尾（会破坏 CI 的字节比较与 shell 脚本）。
- 提交前在 WSL 侧跑 Go 检查（`go vet ./...`、相关包测试），在 Windows 侧跑前端检查（`npm run type-check`、`npm test`）。
