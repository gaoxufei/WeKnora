# env-audit-skill 计划：沙箱环境审计技能

## Context

内网服务器的沙箱镜像刚替换为带办公工具链的 `wechatopenai/weknora-sandbox:main`（office-v2 内容：pandoc/gs/soffice 三模块/typst/python-docx/openpyxl/python-pptx/Pillow/PyMuPDF/pandas/numpy/matplotlib/30 款中文字体），但**智能体本身不知道当前沙箱里有什么**：它可能在工具缺失时盲目尝试 `pip install`（内网无源会卡死），也可能在能力齐全时不敢用。用户要求写一个 WeKnora 技能（SKILL.md 包），让智能体一键探测当前沙箱环境、汇报能力清单，并给出缺工具时的正确行为。

产物为一个 ZIP 技能包（上传到 WeKnora「工具箱 → 技能管理」，安装到沙箱配置，智能体启用后使用）。

## 机制事实（本会话已核实）

- 技能 = ZIP 内含 `SKILL.md`（YAML frontmatter：`name`、`description`，description 是单行触发描述）+ 可选 `scripts/`；格式参考 `examples/skills/pdf-processing/SKILL.md`。
- 执行方式：`read_file(path="skill://<name>/SKILL.md")` 加载说明；脚本用 `shell_exec(skill_name=..., command=...)` 跑，`$WEKNORA_SKILL_DIR` 指向技能安装目录（docs: website-docs/03-features/22-skills-sandbox.md「生成和下载文件」节）。
- **安装由内置安装智能体完成，会读 SKILL.md 并安装其描述的依赖、核对"运行前提"；缺必需工具会判安装失败**（同文档「管理安装与更新」节）。因此 SKILL.md 必须显式写明「零依赖、无需安装」，否则内网下安装智能体尝试 pip/apt 会失败。
- 产物放 `/workspace/output`；脚本不得写 `skill://` 路径。

## Approach

按顺序 4 步；1、2 完成后 3 可立即验证，4 依赖 3 通过。

### 步骤 1：创建技能包源文件

目录 `D:/CODES/weknora-skills/sandbox-env-audit/`（仓库外，属交付物非源码），两个文件，内容如下逐字写入（LF 行尾，见步骤 3 校验）。

`SKILL.md`：

````markdown
---
name: sandbox-env-audit
description: 探测当前沙箱环境可用的工具与库并给出能力结论和降级建议。当用户询问"当前环境有哪些工具/能不能生成 Word、Excel、PPT、PDF/缺什么依赖"，或智能体在开始文件生成任务前需要确认环境能力时使用。零依赖，只读探测，不安装任何东西。
---
# 沙箱环境审计

在不确定沙箱里有什么工具时，跑一次探测脚本，把结果整理成能力清单告诉用户。

## 运行探测

```bash
bash "$WEKNORA_SKILL_DIR/scripts/probe_env.sh"
```

- 只读探测：不安装、不联网下载、不改系统（仅用 /tmp 临时文件）。
- 整个脚本应在 60 秒内完成；脚本永远退出 0，输出里每项标注 [有] 或 [缺]。
- 每个会话在第一次需要用工具前跑一次即可；同一会话不要重复跑（同一沙箱实例内环境不会中途变化）。

## 汇报方式

把输出整理成一张能力表逐项给用户，并给出结论，例如：
「当前沙箱可生成 Word（python-docx 1.2.0）、Excel（openpyxl）、PPT（python-pptx），可转 PDF（LibreOffice writer/calc/impress），可处理 PDF（PyMuPDF），可画图（matplotlib），中文字体 30 款，网络不可达。」

## 缺工具时的行为（重要）

1. 本环境是内网离线部署：**禁止尝试 `pip install`、`apt-get install`、`npm install`**，没有可用源，命令会长时间卡死。
2. 某项 [缺] 时如实告知用户该能力当前不可用，并说明需要运维替换带办公工具链的沙箱镜像（离线安装包 offline-kit：Dockerfile.offline + install_offline.sh，替换 wechatopenai/weknora-sandbox:main 后重启会话生效）。
3. 对当前任务做降级，参考下表「替代路线」；仍然做不到时直接说明，不要虚构能力。

## 能力与用法速查（仅对探测到 [有] 的项承诺可用）

| 任务 | 首选工具 | 缺失时的替代路线 |
| --- | --- | --- |
| 生成/改写 Word | python-docx（脚本方式） | 无；缺 docx 库则不能交付 docx |
| docx/xlsx/pptx → PDF | soffice --headless --convert-to pdf | 缺对应模块则该格式转不了 |
| 生成 Excel（含样式/公式） | openpyxl | pandas.to_excel（也依赖 openpyxl） |
| 生成 PPT | python-pptx | 无 |
| PDF 合并/拆分/加密/抽文本/转图 | PyMuPDF（import pymupdf） | gs 命令行（仅渲染/压缩） |
| 数据汇总/透视 | pandas + numpy | 纯 python 标准库 csv 慢速兜底 |
| 画统计图 | matplotlib（保存 png 放 /workspace/output） | 无 |
| Markdown → PDF | pandoc 转 typst 源 → typst compile（typst 0.15 不直接吃 .md） | md → docx → soffice 转 PDF |
| 图片缩放/水印/缩略图 | Pillow | magick 命令行 |
| 中文渲染 | 系统字体 fonts-noto-cjk（fc-list :lang=zh 计数 > 0 即可用） | 字体数为 0 时 PDF 会出方块，先告警 |
````

`scripts/probe_env.sh`（纯 bash + python3 标准库，无任何第三方依赖，在旧镜像 weknora-sandbox:main 上也必须能跑完）：

```bash
#!/usr/bin/env bash
# 沙箱环境能力探测 — 只读；任何单项失败都不中断；永远退出 0
set +e
line() { printf '%s\n' "------------------------------------------"; }

echo "== 沙箱环境能力探测 $(date '+%F %T') =="
echo "主机: $(uname -srm)  系统: $(. /etc/os-release 2>/dev/null; echo "$PRETTY_NAME")"

line; echo "== 1. 命令行工具 =="
for c in pandoc gs soffice typst magick convert zip unzip python3; do
  if p=$(command -v "$c" 2>/dev/null); then
    v=$("$c" --version 2>/dev/null | head -1)
    [ -z "$v" ] && v="(无版本输出)"
    echo "[有] $c  $p  $v"
  else
    echo "[缺] $c"
  fi
done

line; echo "== 2. LibreOffice 模块 =="
if command -v dpkg-query >/dev/null 2>&1; then
  for m in libreoffice-writer libreoffice-calc libreoffice-impress; do
    st=$(dpkg-query -W -f='${db:Status-Abbrev}' "$m" 2>/dev/null)
    case "$st" in
      *i*) echo "[有] $m（已安装）" ;;
      *)   echo "[缺] $m" ;;
    esac
  done
else
  echo "[?] 无 dpkg-query，跳过模块检查"
fi

line; echo "== 3. Python 库 =="
python3 - <<'PY'
import importlib
mods = ["docx","openpyxl","pptx","PIL","pymupdf","fitz","pandas","numpy","matplotlib","lxml","xlsxwriter"]
for m in mods:
    try:
        mod = importlib.import_module(m)
        v = getattr(mod, "__version__", None) or getattr(mod, "version", "")
        print(f"[有] {m} {v}".rstrip())
    except Exception:
        print(f"[缺] {m}")
PY

line; echo "== 4. 中文字体 =="
if command -v fc-list >/dev/null 2>&1; then
  n=$(fc-list :lang=zh 2>/dev/null | wc -l)
  echo "中文字体数量: $n $([ "$n" -gt 0 ] && echo '[有]可渲染中文' || echo '[缺]PDF会出方块')"
else
  echo "[?] fc-list 不存在，字体状态未知"
fi

line; echo "== 5. 工作区与磁盘 =="
for d in /workspace /workspace/input /workspace/output; do
  if [ -d "$d" ]; then echo "[有] $d"; else echo "[缺] $d（目录不存在）"; fi
done
[ -d /workspace/output ] && touch /workspace/output/.probe-write-test 2>/dev/null \
  && { echo "[有] /workspace/output 可写"; rm -f /workspace/output/.probe-write-test; } \
  || echo "[缺] /workspace/output 不可写"
df -h /workspace 2>/dev/null | tail -1

line; echo "== 6. 网络（仅供参考，不算失败） =="
if command -v curl >/dev/null 2>&1; then
  if curl -m 3 -so /dev/null https://pypi.org/simple/ 2>/dev/null; then
    echo "[有] 出网可用（可达 pypi.org）"
  else
    echo "[缺] 出网不可达/被禁（内网部署属正常，不影响本地工具）"
  fi
else
  echo "[?] curl 不存在，网络状态未知"
fi

line; echo "== 探测结束（本脚本只读，未安装任何东西） =="
exit 0
```

设计说明：`import pymupdf` 与 `fitz` 都探测（新版推荐 pymupdf、旧别名 fitz，报一项即可）；LibreOffice 模块用 `dpkg-query` 查安装状态而不是跑 `soffice` 转换（快且不依赖 X）；网络探测 3 秒超时且仅参考。

### 步骤 2：打包 ZIP

```bash
cd /d/CODES/weknora-skills && python -m zipfile -c sandbox-env-audit.zip sandbox-env-audit
```

得到 `D:/CODES/weknora-skills/sandbox-env-audit.zip`，zip 内为单一顶层目录 `sandbox-env-audit/`（SKILL.md 在其下）。

### 步骤 3：静态验证（两镜像 + 打包结构）

1. 行尾校验：`grep -c $'\r' /d/CODES/weknora-skills/sandbox-env-audit/scripts/probe_env.sh` 输出必须为 `0`（非 0 则 `sed -i 's/\r$//'` 修正后重新打包）。SKILL.md 同样校验。
2. zip 结构：`python -m zipfile -l sandbox-env-audit.zip` 应看到 `sandbox-env-audit/SKILL.md` 与 `sandbox-env-audit/scripts/probe_env.sh`。
3. 新镜像全绿探测（预期：1 节全部 [有]；2 节三模块 [有]；3 节全部 [有]；4 节字体数 30；5 节 /workspace 三目录 [有] 且可写；6 节视网络而定，仅参考）：
   ```bash
   docker run --rm -v "D:/CODES/weknora-skills/sandbox-env-audit/scripts:/probe:ro" weknora-sandbox:office-v2 bash /probe/probe_env.sh
   ```
4. 旧镜像降级报告（预期：soffice/typst/magick [缺]、三模块 [缺]、Python 库除 lxml 外 [缺]、字体 0，退出码仍为 0）：
   ```bash
   docker run --rm -v "D:/CODES/weknora-skills/sandbox-env-audit/scripts:/probe:ro" wechatopenai/weknora-sandbox:main bash /probe/probe_env.sh
   ```

### 步骤 4：本地 UI 端到端 + 服务器交付

1. 本地（localhost:5173 已登录管理员）：「工具箱 → 技能管理」→ 添加 ZIP → 选 `sandbox-env-audit.zip` → 安装到本地沙箱配置 → 智能体编辑器「技能」分区勾选该技能。验证点：安装状态就绪（安装智能体读到「零依赖」声明后不尝试联网装包）。
2. 新会话提问「当前环境有哪些工具，能不能生成 Excel 和 PPT」→ 预期智能体加载技能、`shell_exec` 跑 probe 脚本、汇报能力表且结论正确。
3. 服务器：把 `sandbox-env-audit.zip` 传到服务器任意可取处（如 /offline），浏览器登录服务器实例 → 同样路径上传、安装到服务器的沙箱配置、智能体启用 → 会话实测同 2。

## Critical files & anchors

| 文件 | 说明 |
| --- | --- |
| `D:/CODES/weknora-skills/sandbox-env-audit/SKILL.md` | 全部新建；frontmatter description 必须单行 |
| `D:/CODES/weknora-skills/sandbox-env-audit/scripts/probe_env.sh` | 全部新建；内容见步骤 1，逐字使用 |
| `website-docs/03-features/22-skills-sandbox.md` | 只读参考：安装/执行/`$WEKNORA_SKILL_DIR` 行为 |
| `examples/skills/pdf-processing/SKILL.md` | 只读参考：frontmatter 格式样例 |

## Verification

- 步骤 3 的三条命令即自动化验证：office-v2 全绿矩阵、旧镜像降级报告、两文件 `\r` 计数为 0、zip 结构正确。
- UI 端到端（步骤 4.1–4.2）为行为证明：安装状态「就绪」+ 会话中智能体汇报的能力表与 `docker run` 直跑输出一致。
- 不改任何仓库源码；无需跑仓库测试套件。

## Assumptions & contingencies

- 技能定位为"审计 + 用法速查"而非新造文档生成逻辑：文档生成由智能体按速查表直接用已装工具完成，技能不自带生成脚本。若用户其实想要"公文生成"技能，那是另一个包，本计划不含。
- 安装智能体若仍尝试装依赖导致安装失败：在安装过程抽屉的「安装说明」里补充"本技能零依赖，直接就绪"，并点重试；仍失败则把 SKILL.md 中 python 代码示例段落进一步精简后重新打包上传。
- 服务器上传入口若被隐藏（版本差异）：改用 API `POST /api/v1/skills/catalog`（multipart 字段 `file`）上传后再 `POST /skills/catalog/{id}/install`。
