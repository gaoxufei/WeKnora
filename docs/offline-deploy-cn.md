# WeKnora 内网离线部署（Debian 13 + Docker）

本文档对应构建产物 `custom-20261210`，目标环境为**无外网**的 Debian 13 / amd64 服务器，只使用 Docker Compose 启动。**不需要源码、Go、Node、Python，也不需要在服务器上执行任何构建。**

## 1. 离线包内容

| 文件 | 大小 | 作用 |
|---|---|---|
| `weknora-images-custom-20261210.tar` | 3.7 GiB | 10 个 Docker 镜像 |
| `weknora-images-custom-20261210.tar.sha256` | 101 B | 镜像包校验 |
| `weknora-deploy-custom-20261210.tgz` | 83 KiB | `docker-compose.yml` + `.env.example` + `config/` |

包内镜像：

| 镜像 | 用途 |
|---|---|
| `wechatopenai/weknora-app:custom-20261210` | Go 后端（含数据库迁移） |
| `wechatopenai/weknora-ui:custom-20261210` | 前端 + nginx |
| `wechatopenai/weknora-docreader:custom-20261210` | 文档解析 gRPC |
| `paradedb/paradedb:v0.25.11-pg17` | PostgreSQL 17 + 向量检索 |
| `redis:7.0-alpine` | 缓存 / 队列 |
| `pgsty/minio:RELEASE.2026-08-04T00-00-00Z` | 对象存储（WeKnora 与 Langfuse 共用） |
| `neo4j:2025.10.1` | 知识图谱 |
| `clickhouse/clickhouse-server:24.8` | Langfuse 分析库 |
| `langfuse/langfuse:3` | Langfuse Web |
| `langfuse/langfuse-worker:3` | Langfuse Worker |

**不包含任何业务数据。** 部署后是全新空库，用户、模型配置、知识库都需要重新创建。

## 2. 前置检查

```bash
cat /etc/debian_version        # 13.x
uname -m                       # x86_64
docker version                 # >= 20.10
docker compose version         # v2；若只有 docker-compose v2 也可用
df -h /opt                     # 建议 >= 50G
free -g                        # 建议 >= 16G（含 Langfuse/Neo4j）
```

如果 `docker compose` 命令不存在：

```bash
# Debian 13 自带的是 docker-compose（v2 独立命令），两种处理任选
docker-compose version
# 或软链成插件
ln -s "$(command -v docker-compose)" /usr/libexec/docker/cli-plugins/docker-compose
```

## 3. 目录与导入

目录固定 `/opt/weknora`，**升级时不要改名**（Docker 卷名默认带目录名）。

```bash
mkdir -p /opt/weknora && cd /opt/weknora

# 校验镜像包
sha256sum -c weknora-images-custom-20261210.tar.sha256

# 导入镜像（约 3–5 分钟）
docker load -i weknora-images-custom-20261210.tar

# 解压部署描述文件
tar xzf weknora-deploy-custom-20261210.tgz
cp .env.example .env
```

## 4. 配置 `.env`

### 4.1 必改项

| 变量 | 值 |
|---|---|
| `WEKNORA_VERSION` | `custom-20261210`（**必须**，包内没有 `latest`） |
| `DB_USER` / `DB_PASSWORD` / `DB_NAME` | 首次初始化生效，之后改密码要同步改库 |
| `REDIS_PASSWORD` | 随机字符串 |
| `JWT_SECRET` | `openssl rand -hex 32` |
| `SYSTEM_AES_KEY` | `openssl rand -hex 16`（32 字符），**升级必须沿用** |
| `FRONTEND_PORT` | 默认 `80`，被占用时改成如 `8858` |
| `APP_PORT` | 默认 `8080` |
| `TZ` | `Asia/Shanghai` |
| `WEKNORA_BOOTSTRAP_SYSTEM_ADMIN_EMAIL` | 首个注册账号的邮箱，用于自动提权 |
| `DISABLE_REGISTRATION` | 首次 `false`，注册管理员后改 `true` |

### 4.2 MinIO

```dotenv
STORAGE_TYPE=minio
MINIO_ENDPOINT=minio:9000
MINIO_ACCESS_KEY_ID=<随机>
MINIO_SECRET_ACCESS_KEY=<随机>
MINIO_BUCKET_NAME=weknora
MINIO_USE_SSL=false
```

桶由 app 首次使用时自动创建。

### 4.3 Neo4j

```dotenv
NEO4J_ENABLE=true
NEO4J_URI=bolt://neo4j:7687
NEO4J_USERNAME=neo4j
NEO4J_PASSWORD=<随机，不要用默认 password>
```

### 4.4 Langfuse

```dotenv
LANGFUSE_ENABLED=true
LANGFUSE_HOST=http://langfuse-web:3000
LANGFUSE_PUBLIC_KEY=pk-lf-internal
LANGFUSE_SECRET_KEY=sk-lf-internal
LANGFUSE_SALT=<openssl rand -base64 32>
LANGFUSE_ENCRYPTION_KEY=<openssl rand -hex 32>
LANGFUSE_NEXTAUTH_SECRET=<openssl rand -base64 32>
LANGFUSE_NEXTAUTH_URL=http://<内网IP>:3000
LANGFUSE_S3_MEDIA_UPLOAD_ENDPOINT=http://<内网IP>:9100
LANGFUSE_CLICKHOUSE_PASSWORD=<随机>
LANGFUSE_MINIO_USER=<随机>
LANGFUSE_MINIO_PASSWORD=<随机>

# 首次启动自动创建组织/项目/用户，省去 UI 注册
LANGFUSE_INIT_ORG_ID=WeKnora
LANGFUSE_INIT_ORG_NAME=WeKnora
LANGFUSE_INIT_PROJECT_ID=WeKnora
LANGFUSE_INIT_PROJECT_NAME=WeKnora
LANGFUSE_INIT_PROJECT_PUBLIC_KEY=pk-lf-internal
LANGFUSE_INIT_PROJECT_SECRET_KEY=sk-lf-internal
LANGFUSE_INIT_USER_EMAIL=admin@example.local
LANGFUSE_INIT_USER_PASSWORD=<随机>
```

`.env.example` 里的 `LANGFUSE_PUBLIC_KEY=pk-lf-xxxxxxxx` 是占位符，必须替换。

### 4.5 模型

```dotenv
OLLAMA_OPTIONAL=true
OLLAMA_BASE_URL=http://<内网Ollama地址>:11434
```

不接 Ollama 时保持默认，启动只会告警。OpenAI 兼容端点（vLLM / one-api 等）在部署后到「设置 → 模型管理」里配置。

## 5. 启动

```bash
cd /opt/weknora
P="--profile minio --profile neo4j --profile langfuse"

# 启动前确认没有缺失镜像；有 MISSING 先别启动
for i in $(docker compose $P config --images); do
  docker image inspect "$i" >/dev/null 2>&1 || echo "MISSING $i"
done

docker compose $P up -d --no-build
docker compose $P ps
```

所有服务 healthy 后检查后端：

```bash
curl -fsS http://127.0.0.1:8080/health
```

若使用 `docker-compose`（带连字符），把上面命令中的 `docker compose` 替换即可。

## 6. 首次使用

1. 浏览器打开 `http://<内网IP>:<FRONTEND_PORT>`，注册账号。
2. 用 `WEKNORA_BOOTSTRAP_SYSTEM_ADMIN_EMAIL` 对应的邮箱注册后自动获得系统管理员权限。
3. 把 `DISABLE_REGISTRATION` 改为 `true`，`docker compose up -d app` 重启后端。
4. 「设置 → 模型管理」配置 OpenAI 兼容端点：Base URL、API Key、对话模型、Embedding 模型。
5. 新建知识库，上传文档，确认解析（docreader）与问答正常。
6. 打开 Langfuse（`http://<内网IP>:3000`）确认能看到 trace。

## 7. 端口

| 服务 | 宿主端口 | 说明 |
|---|---|---|
| frontend | `${FRONTEND_PORT}`（80） | 页面与 `/api/` 入口 |
| app | `${APP_PORT}`（8080） | 后端直连，可选 |
| langfuse-web | 3000 | 可观测 UI |
| langfuse-minio | 9100 / 9101 | 媒体上传 / 控制台 |
| neo4j | 7474 / 7687 | 建议只对内网开放 |
| minio | 9000 / 9001 | 建议只对内网开放 |

防火墙只放行实际使用的端口，例如：

```bash
firewall-cmd --add-port=80/tcp --permanent && firewall-cmd --reload
```

## 8. 升级与回滚

```bash
# 升级：导入新镜像包 → 修改 WEKNORA_VERSION → 重启
docker load -i weknora-images-<newtag>.tar
sed -i 's/^WEKNORA_VERSION=.*/WEKNORA_VERSION=<newtag>/' .env
docker compose --profile minio --profile neo4j --profile langfuse up -d --no-build
```

回滚：把 `WEKNORA_VERSION` 改回旧 tag 再 `up -d`。旧镜像仍在本地，数据卷不动。

`SYSTEM_AES_KEY` 升级时保持不变，否则已加密的模型 API Key 无法解密。

## 9. 备份

```bash
source .env
docker compose exec -T postgres pg_dump -U "$DB_USER" -d "$DB_NAME" -Fc > backup-$(date +%F).dump

# 文件与图谱数据（卷名前缀取决于目录名，这里是 weknora）
for v in data-files minio_data neo4j-data langfuse_clickhouse_data langfuse_minio_data; do
  docker run --rm -v "weknora_$v":/data -v "$PWD":/out alpine \
    tar czf "/out/$v-$(date +%F).tgz" -C /data .
done
```

`docker compose down` 保留数据卷；`down -v` 会删除全部数据，禁止用于常规升级。

## 10. 常见故障

| 现象 | 原因 | 处理 |
|---|---|---|
| `up` 时尝试联网拉镜像 | `WEKNORA_VERSION` 与导入 tag 不一致 | 改为 `custom-20261210` |
| `env file .env not found` | 缺 `.env` | `cp .env.example .env` |
| app 启动报配置读取失败 | `config/config.yaml` 不存在，Docker 建了同名目录 | 从部署包重新解压 `config/` |
| 容器 `exec format error` | 架构不匹配 | 确认服务器 `uname -m` 为 x86_64 |
| 能登录但对话失败 | 模型端点不可达或未配置 | `curl` 测试端点，检查模型管理 |
| Langfuse 媒体上传失败 | `LANGFUSE_S3_MEDIA_UPLOAD_ENDPOINT` 指向 localhost | 改成内网 IP:9100 |
| 数据「消失」 | 部署目录改名导致卷名变化 | 固定 `/opt/weknora` |
| 端口占用 | 80/3000/7474 等被占用 | 改 `.env` 对应端口 |

## 11. 数据卷

| 卷 | 内容 |
|---|---|
| `weknora_postgres-data` | 业务数据库 |
| `weknora_data-files` | 本地文件存储（`STORAGE_TYPE=local` 时） |
| `weknora_minio_data` | 对象存储 |
| `weknora_neo4j-data` | 知识图谱 |
| `weknora_langfuse_clickhouse_data` | Langfuse 事件 |
| `weknora_langfuse_minio_data` | Langfuse 媒体 |
| `weknora_docreader-tmp` | 解析临时文件 |
