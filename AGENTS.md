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

## 内网 Docker 部署（离线）

目标环境：内网服务器无外网、首次部署。镜像在本机（WSL）构建后 `docker save`，服务器 `docker load` 后只跑 `docker compose`，**不在服务器上 build**。本节不影响上面的本地开发约定。

### 1. 构建并打 tag（WSL）

```bash
cd /mnt/d/Code/COMPANY/WeKnora
TAG="custom-$(date +%Y%m%d)"

./scripts/build_images.sh --app
./scripts/build_images.sh --docreader
./scripts/build_images.sh --frontend

docker tag wechatopenai/weknora-app:latest       wechatopenai/weknora-app:$TAG
docker tag wechatopenai/weknora-ui:latest        wechatopenai/weknora-ui:$TAG
docker tag wechatopenai/weknora-docreader:latest wechatopenai/weknora-docreader:$TAG
```

- `build_images.sh` 一次只接受一个构建参数，传多个只执行第一个；不要用 `--all`（会构建 4 个沙箱变体，内网通常不需要）。
- 构建上下文是当前工作区，未提交的改动会进镜像；不要用 `git archive` 传源码再构建。
- 默认 `linux/amd64`。服务器是 ARM 时需 `buildx` 交叉构建，docreader 在 ARM 上更复杂，先确认 `uname -m`。

### 2. 导出与传输

默认启动只需 5 个镜像；`--profile searxng/minio/neo4j/...` 才额外带对应镜像。

| 镜像 | 来源 |
|---|---|
| `wechatopenai/weknora-app:$TAG` | 本机构建 |
| `wechatopenai/weknora-ui:$TAG` | 本机构建 |
| `wechatopenai/weknora-docreader:$TAG` | 本机构建 |
| `paradedb/paradedb:v0.25.11-pg17` | 公网拉取 |
| `redis:7.0-alpine` | 公网拉取 |

```bash
docker pull paradedb/paradedb:v0.25.11-pg17
docker pull redis:7.0-alpine
docker save -o ~/weknora-images-$TAG.tar \
  wechatopenai/weknora-app:$TAG wechatopenai/weknora-ui:$TAG \
  wechatopenai/weknora-docreader:$TAG \
  paradedb/paradedb:v0.25.11-pg17 redis:7.0-alpine
sha256sum ~/weknora-images-$TAG.tar > ~/weknora-images-$TAG.tar.sha256
```

tar 放 WSL 原生路径（`~`），不要放 `/mnt/d`。docreader 镜像很大，预留 ≥20GB 磁盘。

### 3. 内网服务器首次部署

目录固定，升级时不要改名（数据卷名默认带目录名）：

```
/opt/weknora/
├── docker-compose.yml
├── .env                 # 必需，compose 的 env_file 是硬依赖
├── config/config.yaml   # 必需，见“已知坑”
└── docker/searxng/      # 仅启用 searxng profile 时需要
```

```bash
sha256sum -c weknora-images-*.sha256
docker load -i weknora-images-*.tar
```

`.env` 从 `.env.example` 复制，至少改：

| 变量 | 值 |
|---|---|
| `WEKNORA_VERSION` | 与上面的 `$TAG` 一致，否则 compose 按 `latest` 找镜像并尝试联网拉取 |
| `DB_USER` / `DB_PASSWORD` / `DB_NAME` | 首次初始化即生效，之后改密码要同步改库 |
| `REDIS_PASSWORD` | 随机 |
| `JWT_SECRET` | `openssl rand -hex 32` |
| `SYSTEM_AES_KEY` | `openssl rand -hex 16`（32 字符）；升级必须沿用，否则已加密凭据无法解密 |
| `STORAGE_TYPE` | `local`（走 `data-files` 卷） |
| `RETRIEVE_DRIVER` | `postgres`（无需额外向量库） |
| `OLLAMA_BASE_URL` | 内网 Ollama 地址；没有则保持默认，`OLLAMA_OPTIONAL=true` 只告警 |
| `FRONTEND_PORT` / `APP_PORT` | 默认 80 / 8080，按需改 |
| `WEKNORA_BOOTSTRAP_SYSTEM_ADMIN_EMAIL` | 首次注册后自动提权的管理员邮箱 |
| `DISABLE_REGISTRATION` | 首次保持 `false`，注册管理员后再改 `true` 并重启 app |

```bash
cd /opt/weknora

# 先确认 5 个镜像都在本地；有 MISSING 说明 tag 不一致或镜像没 load
for i in $(docker compose config --images); do
  docker image inspect "$i" >/dev/null 2>&1 || echo "MISSING $i"
done

docker compose up -d --no-build
docker compose ps
curl -fsS http://127.0.0.1:8080/health
```

数据库不用手工建表：`AUTO_MIGRATE=true` 启动时执行镜像内 `migrations/`，新增 migration 重建 app 镜像即可生效。浏览器访问 `http://<内网IP>:<FRONTEND_PORT>`。

### 4. 首次可用性检查

- 模型必须内网可达：内网 Ollama，或在「设置 → 模型管理」配 OpenAI 兼容端点。否则系统能启动但无法对话/向量化。
- 按实际端口放行防火墙，例如 `firewall-cmd --add-port=80/tcp --permanent && firewall-cmd --reload`。
- 文件存储走命名卷，不要手动删卷。

### 5. 升级 / 回滚 / 备份

```bash
# 开发机：重建、打新 TAG、导出，重复第 1–2 步
# 内网：load 新包，改 .env 的 WEKNORA_VERSION，再 up
docker load -i weknora-images-<newtag>.tar
docker compose up -d --no-build
```

回滚：`WEKNORA_VERSION` 改回旧 tag，`docker compose up -d`；旧镜像仍在本地，数据卷不动。

```bash
source .env
docker compose exec -T postgres pg_dump -U "$DB_USER" -d "$DB_NAME" -Fc > backup-$(date +%F).dump
```

`docker compose down` 保留数据卷；`down -v` 删库和文件，禁止用于常规升级。

### 6. 已知坑

1. 只拷 `docker-compose.yml` 不拷 `config/`：`./config/config.yaml` 的 bind mount 源不存在时 Docker 会创建同名目录，app 启动失败。
2. 缺 `.env`：`env_file: [.env]` 使 compose 直接解析失败；`start_all.sh` 有兜底，`docker compose` 没有。
3. `WEKNORA_VERSION` 与 load 的 tag 不一致：compose 会找不存在的镜像并联网拉取，内网表现为卡住或报错。
4. 已有私有 registry（Harbor）时，可把 `docker save/load` 换成 push/pull，再 `docker tag` 回 `wechatopenai/...:$TAG`，compose 不用改。
