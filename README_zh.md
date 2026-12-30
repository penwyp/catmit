<div align="center">
  <img src="catmit.png" alt="catmit logo" width="200" height="200">
  
  # catmit

  **AI 驱动的 Git 提交信息生成器**

  [![Go Report Card](https://goreportcard.com/badge/github.com/penwyp/catmit)](https://goreportcard.com/report/github.com/penwyp/catmit)
  [![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
  [![Release](https://img.shields.io/github/release/penwyp/catmit.svg)](https://github.com/penwyp/catmit/releases)
  [![Go Version](https://img.shields.io/github/go-mod/go-version/penwyp/catmit)](https://golang.org/doc/devel/release.html)
  [![Coverage](https://img.shields.io/badge/coverage-85%25-brightgreen)](https://github.com/penwyp/catmit)

  *再也不用为提交信息发愁！让 AI 为你生成完美的规范化提交信息。*

  [English](README.md) | [中文](README_zh.md)
</div>

## 为什么选择 catmit？

| 特性 | 手动提交 | 其他工具 | catmit |
|------|---------|---------|---------|
| **质量** | 不一致 | 基于模板 | AI 驱动，上下文相关 |
| **速度** | 思考缓慢 | 快速但通用 | 快速 + 智能 |
| **规范化提交** | 手动努力 | 基础支持 | 完美合规 |
| **多语言** | 无 | 有限 | 中文 + 英文 |
| **上下文感知** | 仅靠大脑 | 基础 | 完整 git 历史分析 |
| **定制化** | 完全控制 | 有限 | 灵活的多提供商支持 |

## 特性

- **AI 驱动**: 使用先进的 LLM 分析你的代码变更并生成有意义的提交信息
- **规范化提交**: 遵循 Conventional Commits 格式，包含合适的类型、范围和描述
- **精美 TUI**: 交互式终端界面，实时进度指示器
- **多语言支持**: 支持中文和英文输出
- **快速可靠**: 使用 Go 构建，具有强大的错误处理和超时支持
- **灵活使用**: 支持交互式和自动化（CI/CD）模式
- **智能分析**: 分析 git 历史、文件变更和仓库上下文
- **多种提供商**: 支持 DeepSeek、OpenAI、Azure OpenAI、Anthropic、Gemini、火山引擎方舟、Ollama 以及任何 OpenAI 兼容 API

## 使用方法

### 基本用法

已有暂存内容时，catmit 只分析并提交暂存区的改动，支持 `git add -p` 选中的部分修改。暂存区为空时，默认会包含全部改动和未跟踪文件。指定 `--stage-all=false` 可要求先手动暂存。如果在确认期间暂存内容发生变化，请检查后重新运行。

提交成功后默认推送到 `origin`。只想本地提交时使用 `--push=false`。`--dry-run` 按相同规则预览，不会暂存、提交或推送。没有可提交的内容时退出码为 1，避免继续执行 `&&` 后面的命令。

```bash
# 交互式模式，带 TUI
catmit

# 无需确认直接提交
catmit -y

# 仅预览信息（试运行）
catmit --dry-run

# 生成中文提交信息
catmit -l zh

# 设置自定义超时时间（默认：20秒）
catmit -t 60

# 提供种子文本以获得更好的上下文（通过位置参数）
catmit "修复用户认证"

# 或使用 --seed 标志（效果相同）
catmit --seed "修复用户认证"
```

### 高级用法
```bash
# 静默模式（无 TUI，直接输出）
catmit --dry-run -y

# 组合选项
catmit -y -l zh -t 60

# 测试你的配置
catmit --dry-run

# 获取帮助
catmit --help

# 查看版本
catmit --version
```

## 安装

### 安装方法

#### 使用 Homebrew (macOS/Linux)
```bash
brew tap penwyp/catmit
brew install catmit
```

#### 使用 Go
```bash
go install github.com/penwyp/catmit@latest
```

#### 下载二进制文件
从 [GitHub Releases](https://github.com/penwyp/catmit/releases) 下载适合你平台的最新版本。

#### 验证安装
```bash
catmit --version
```

### 快速配置

1. **选择你的 LLM 提供商**（参见下方的 [LLM 提供商配置](#llm-提供商配置)）
2. **为你选择的提供商设置环境变量**
3. **做一些修改并暂存：**
   ```bash
   git add .
   ```
4. **生成并提交：**
   ```bash
   catmit
   ```

## LLM 提供商配置

catmit 通过三个环境变量支持多个 LLM 提供商。根据你选择的提供商进行配置：

### DeepSeek（默认推荐）
```bash
# 必需
export CATMIT_LLM_API_KEY="sk-your-deepseek-api-key"

# 可选（这些是默认值）
export CATMIT_LLM_API_URL="https://api.deepseek.com/v1/chat/completions"
export CATMIT_LLM_MODEL="deepseek-chat"
```

**获取 API 密钥：** [DeepSeek 控制台](https://platform.deepseek.com/api_keys)

### 火山引擎方舟
```bash
# 必需
export CATMIT_LLM_API_KEY="your-volcengine-api-key"
export CATMIT_LLM_API_URL="https://ark.cn-beijing.volces.com/api/v3/chat/completions"
export CATMIT_LLM_MODEL="deepseek-v3-250324"
```

**获取 API 密钥：** [火山引擎方舟控制台](https://console.volcengine.com/ark)

### OpenAI
```bash
# 必需
export CATMIT_LLM_API_KEY="sk-your-openai-api-key"
export CATMIT_LLM_API_URL="https://api.openai.com/v1/chat/completions"
export CATMIT_LLM_MODEL="gpt-4"
```

**获取 API 密钥：** [OpenAI API 密钥](https://platform.openai.com/api-keys)

### Azure OpenAI
```bash
# 必需
export CATMIT_LLM_PROVIDER="azure"
export CATMIT_LLM_API_KEY="your-azure-api-key"
export CATMIT_LLM_API_URL="https://your-resource.openai.azure.com"
export CATMIT_LLM_MODEL="your-deployment-name"
```

**设置步骤：**
1. 从 [Azure OpenAI 服务](https://azure.microsoft.com/zh-cn/products/ai-services/openai-service) 获取 API 密钥
2. 将 `your-resource` 替换为你的 Azure OpenAI 资源名称
3. 将 `your-deployment-name` 替换为你的模型部署名称（例如：`gpt-4`、`gpt-35-turbo`）

### 其他 OpenAI 兼容提供商
```bash
# 必需 - 根据你的提供商调整
export CATMIT_LLM_API_KEY="your-api-key"
export CATMIT_LLM_API_URL="https://your-provider.com/v1/chat/completions"
export CATMIT_LLM_MODEL="your-model-name"
```

### CLI 工具模式（实验性）

catmit 可以使用本地 CLI 工具而不是 API 调用来生成提交信息。这对于已安装 AI 工具或希望使用本地模型的用户很有用。

```bash
# 必需 - 启用 CLI 模式
export CATMIT_LLM_PROVIDER="cli"
export CATMIT_LLM_CLI_TOOL="claude"  # 或使用绝对路径如 /usr/local/bin/claude

# 支持的工具（使用二进制名称或完整路径）：
# - claude（Claude Code CLI）
# - cursor-agent（Cursor Agent CLI）
# - gemini（Gemini CLI）
# - qwen, qwen-code（通义千问 Code）
# - aichat（AIChat 工具）
# - ollama（Ollama 本地模型）

# Ollama 特定配置（可选）
export CATMIT_LLM_MODEL="llama2"  # 可选，默认为 llama2
```

**使用示例：**
```bash
# 使用 Claude Code
export CATMIT_LLM_PROVIDER=cli
export CATMIT_LLM_CLI_TOOL=claude
catmit

# 使用 Cursor Agent
export CATMIT_LLM_PROVIDER=cli
export CATMIT_LLM_CLI_TOOL=cursor-agent
catmit --timeout 60

# 使用 Gemini CLI
export CATMIT_LLM_PROVIDER=cli
export CATMIT_LLM_CLI_TOOL=gemini
catmit
```

**重要说明：**
- **无降级机制**：如果 CLI 工具失败，catmit 将退出（不会自动回退到 API）
- **用户控制**：必须显式设置两个环境变量
- **工具验证**：catmit 启动时会验证工具是否存在且可执行
- **认证**：CLI 工具使用自己的认证方式（无需 API 密钥）
- **超时时间**：某些 CLI 工具可能需要比默认的 20 秒更长的超时时间

### 环境变量参考

| 变量 | 描述 | 必需 | 默认值 |
|------|------|------|--------|
| `CATMIT_LLM_PROVIDER` | LLM 提供商类型（`azure`、`anthropic`、`gemini`、`ollama`、`cli` 或留空使用 OpenAI 兼容） |  否 | OpenAI 兼容 |
| `CATMIT_LLM_API_KEY` | 你选择的提供商的 API 密钥（CLI 模式不需要） |  是* | - |
| `CATMIT_LLM_API_URL` | API 端点（OpenAI 兼容为完整 URL，Azure 为基础 URL） |  否 | `https://api.deepseek.com/v1/chat/completions` |
| `CATMIT_LLM_MODEL` | 模型名称（OpenAI 兼容）或部署名称（Azure） |  否 | `deepseek-chat` |
| `CATMIT_LLM_CLI_TOOL` | CLI 工具名称或路径（仅 CLI 模式） |  是** | - |
| `CATMIT_LLM_HISTORY` | 本地 JSONL 路径，设为 `off` 可关闭 | 否 | `~/.local/state/catmit/history.jsonl` |

*仅 API 模式需要  
**仅 CLI 模式需要

### 模型调用记录

catmit 默认将所有仓库的模型调用追加到同一个文件。设置了绝对路径 `XDG_STATE_HOME` 时，默认文件为 `$XDG_STATE_HOME/catmit/history.jsonl`。用 `CATMIT_LLM_HISTORY` 可以指定其他路径。

每次调用写入两行，通过 `request_id` 配对。同一次命令中的调用共享 `session_id`。查看最近一次调用可以运行 `tail -n 2 ~/.local/state/catmit/history.jsonl`。

- `request` 记录工作目录、模型或 CLI 工具、完整的 system 和 user 消息。HTTP 调用还保留实际发送的 JSON 请求体 `raw_request`。
- `response` 记录状态、耗时、格式校验和修复前的助手消息，以及客户端读取的 HTTP 响应体或 CLI 标准输出 `raw_response`。流式请求失败时保留已收到的内容。进程被强制终止时可能只留下请求。

文件以 `0600` 权限创建。记录不含请求头和 URL 查询参数，但会明文保存提示词中的代码、diff 和模型输出，可能包含敏感信息。文件持续追加，不自动清理。请放在仓库外。写入失败时 catmit 会向标准错误输出警告并继续执行。

### 提供商映射配置

catmit 通过配置文件自动检测 git 托管提供商。默认配置将常见的 git 主机映射到其对应平台：

**配置文件位置**: `~/.config/catmit/providers.yaml`

此文件在首次运行时自动创建，包含默认映射。你可以自定义它以添加自己的 git 托管服务：

```yaml
# 默认提供商映射
hosts:
  github.com: github
  gitlab.com: gitlab
  bitbucket.org: bitbucket
  # 添加自定义企业主机
  git.company.com: github    # GitHub 企业版
  gitlab.internal.com: gitlab # GitLab 自托管
```

**功能特性**：
-  基于 git 远程 URL 自动检测 PR 提供商
-  热重载：更改立即生效，无需重启
-  企业支持：将内部 git 主机映射到支持的提供商
-  需要时可使用 `--pr-provider` 标志覆盖

## 更多命令

### 合并提交信息

#### 编辑器模式（草稿信息）
```bash
# 将多个提交信息合并为一个（打开编辑器）
catmit squash-draft

# 跳过确认，直接输出
catmit squash-draft --yes

# 生成中文提交信息
catmit squash-draft --lang zh

# 自定义超时时间
catmit squash-draft --timeout 60

# 预览模式，不复制到剪贴板
catmit squash-draft --dry-run

# 示例工作流：
$ catmit squash-draft
# 打开默认编辑器输入提交信息
# 每行一个提交信息，保存并退出

# 生成的结果（自动复制到剪贴板）：
feat: 实现完整的认证系统

- 添加基于 JWT 的用户认证功能
- 修复移动端登录错误
- 更新认证相关文档

 已复制到剪贴板
```

#### 历史模式（合并未推送的提交）
```bash
# 使用交互式变基合并未推送的提交
catmit squash-history

# 跳过确认（自动确认）
catmit squash-history --yes

# 生成中文提交信息
catmit squash-history --lang zh

# 自定义超时时间
catmit squash-history --timeout 60

# 示例工作流：
$ catmit squash-history
# 分析未推送的提交
# 使用 AI 生成合并的提交信息
# 执行交互式变基并创建备份分支
# 变基完成成功
# 备份分支：backup-feature-branch-20250122-123456
```

**合并历史功能：**
-  **智能分析**：自动检测未推送的提交
-  **AI 生成信息**：从多个提交中创建有意义的提交信息
-  **安全第一**：在进行更改前创建备份分支
-  **TUI 界面**：交互式终端界面用于确认和监控
-  **基础分支检测**：自动检测 main/master 作为基础分支

### Git 操作中断后的处理

取消时，catmit 会等待 Git 释放锁。对支持 `core.lockfilePid` 的 Git，catmit 仅为当前命令开启 PID 记录。若 Git 被强制终止，catmit 会清理标有该子进程 PID 的残留锁。下次写入前也会检查本次操作涉及的锁，清理后继续执行，不会重放提交或推送。

对于没有 PID 的锁，等锁文件最后修改满 5 分钟后再重试。只有 `ps` 未发现 Git 进程且 `lsof` 确认文件未被打开时，catmit 才会自动清理。无法确认时会保留锁，并在标准错误中提示路径和原因。进程检查仅覆盖本机，共享文件系统需先确认其他主机没有进行 Git 操作。

### 语义化版本标签

`catmit tag` 只给已提交代码创建并推送 annotated tag，全程不调用 LLM，也不读取项目配置文件或 LLM 配置。无需 API Key。标签指向当前 HEAD，已暂存、未暂存和未跟踪的文件均保持原样。

```bash
# 默认按上海日期计数，例如 v1.2.4-dev.20261105.1
catmit tag

# 帮助包含完整说明、时区和递增规则
catmit tag --help

# 预览（会读取/获取 Git 引用，不创建提交、tag 或推送）
catmit tag --dry-run

# 只输出一行版本号，便于注入流水线变量，不创建或推送 tag
version="$(catmit tag --print)"

# 使用带秒和时区标记的长格式
catmit tag --long-timestamp

# 不带时间戳，仍递增预发布序号：v1.2.4-dev.2
catmit tag --notimestamp

# RC 预发布；--pre=rc 也可用
catmit tag --pre rc

# 使用 UTC 或其他 IANA 时区
catmit tag --timezone UTC
catmit tag --timezone Asia/Tokyo

# 正式发布：v1.2.4，没有预发布后缀和时间戳
catmit tag --release

# 显式指定从正式基线递增 minor
catmit tag --release --bump minor

# 完全按给定名称打 tag，不自动附加后缀
catmit tag --tag 1.2.4-rc.1

# 指定远程、跳过确认
catmit tag --remote upstream --yes
```

**递增规则：**

- 以当前 HEAD 可达的最新远程正式 tag 为基准，保留历史 `v`／无 `v` 前缀。无版本历史时使用 `--initial`，默认 `v0.1.0`。
- `--bump auto` 检查正式基线以来的全部提交：破坏性变更（`!` 或 `BREAKING CHANGE`）在 0.x 阶段升 minor，从 1.0.0 起升 major。已有 0.x 正式版时，可用 `--release --bump major` 发布 1.0.0。`feat` 升 minor，其余升 patch。实际发布和 `--print` 都允许不符合 Conventional Commits 的提交：保留能识别出的 feat／破坏性变更判断，否则静默回退为 patch，可用 `--bump patch|minor|major` 覆盖。首次版本由 `--initial` 决定。
- 同一轮预发布保持核心版本，每个版本和通道分别计数；新功能或破坏性变更可以提高目标版本，显式 `--bump` 可以选择另一条版本线。
- 默认生成 `dev.YYYYMMDD.N`。同一核心版本取远程当天最大序号加一，每天从 `1` 开始，不补零。其他通道按核心版本独立递增，默认生成 `alpha.1`、`beta.1`、`rc.1` 等。
- 例如 `v1.2.4-dev.20261105.9 → v1.2.4-dev.20261105.10 → v1.2.4-dev.20261106.1 → v1.2.4-rc.1 → v1.2.4`。同一提交可多次预发布，也可直接转正式版。正式版后需有新提交才能再次发布。
- 旧格式 `dev.24.202611051115` 不占用当天序号。首次切换会生成 `dev.20261105.1`。请同步升级所有打标签的客户端，旧版会把日期误读为序号。
- `--notimestamp` 延续旧序号，例如从上述旧格式生成 `dev.25`。同一核心版本已有日期格式的 dev 标签后，禁止切回 `dev.N`，以免版本倒退。新核心版本可以重新选择。
- 既有标签不会被覆盖。发布前会复查远程标签，同一日期和序号即使时间后缀不同也视为冲突。并发冲突后重新运行命令即可重新计算。

**时间与参数：**

- 日期在生成计划时按 `--timezone` 确定，默认 `Asia/Shanghai`，支持 IANA 时区和夏令时。同一核心版本已有更晚的 dev 日期时，命令会报错，请检查时钟和时区。
- `--long-timestamp` 给 dev 当天序号追加时间，例如 `dev.20261105.1.153000UTC8`，与默认格式共享当天序号。其他通道追加完整日期和时间，例如 `rc.1.20261105.073000Z`。非整点时区使用 `UTC5-30` 等标记。该参数与 `--notimestamp`、`--release`、`--tag` 互斥。
- 显式 `--timezone` 与 `--notimestamp` 冲突；正式版不带时间，因此 `--release` 与显式 `--timezone` 冲突。
- `--pre`、`--release`、`--tag` 互斥。`--tag` 也不能与 `--bump`、`--initial`、`--notimestamp`、`--timezone` 混用。
- 所有行为只通过命令行参数控制。原 `tag [SEED_TEXT]`、`--seed`、`--lang`、`--stage-all` 已移除；请先自行完成提交。


**流水线仅计算版本：** `--print` 成功时 stdout 只有版本号及换行，错误和 `--debug` 日志进入 stderr，失败返回非零退出码。它不会确认、提交、创建或推送 tag，允许 detached HEAD 和脏工作区，只根据已提交的历史计算。它跳过发布专用的新提交和 tag 占用检查，不会因为另一条分支已发布同一核心版本而中止。每次计算仍查询一次远程 tag，优先在本地解析远程返回的确切提交 ID，仅在对象缺失时获取对象，不创建本地 tag；浅克隆需先执行 `git fetch --unshallow --no-tags origin`。它与 `--dry-run` 互斥，其他版本／时区参数照常使用。

只输出不会保留版本或推进序号，因此重复运行可能产生同一版本（默认格式下，远程标签不变时同一天内会得到相同结果）。`--print` 遇到非规范提交时，会根据能识别出的提交递增，无法识别时静默回退为 patch；可用 `--bump` 覆盖。即使 HEAD 已是最新正式版本，`--print` 也能计算下一版本，默认递增 patch；仅实际打 tag 时要求正式版本后有新提交。

例如 catmit 源码位于蓝盾 `${{ci.workspace}}/catmit`，业务仓库位于 `${{ci.workspace}}/${{REPO_DIR}}`，可使用以下 Shell 步骤。先确定并导出版本，再执行构建，让 `build.sh` 也能读取版本。已有 `ZHIYAN_PKG_VERSION` 会保留：

```bash
set -e

workspace="${{ci.workspace}}"
catmit_bin="$workspace/catmit/bin/catmit"

# 在构建节点编译 catmit（需要 Go 和 Git）
(
    cd "$workspace/catmit"
    mkdir -p bin
    go build -o "$catmit_bin" .
)

# 必须在业务仓库计算版本
cd "$workspace/${{REPO_DIR}}"
zhiyan_pkg_version="${{ZHIYAN_PKG_VERSION}}"
if [ -z "$zhiyan_pkg_version" ]; then
    if [ "$(git rev-parse --is-shallow-repository)" = "true" ]; then
        git fetch --unshallow --no-tags origin
    fi
    zhiyan_pkg_version="$("$catmit_bin" tag --print)"
fi

if [[ ! "$zhiyan_pkg_version" =~ ^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$ ]]; then
    printf '非法 Docker tag：%s\n' "$zhiyan_pkg_version" >&2
    exit 1
fi

export ZHIYAN_PKG_VERSION="$zhiyan_pkg_version"
setEnv "ZHIYAN_PKG_VERSION" "$ZHIYAN_PKG_VERSION"
sh build.sh
```

上述 Bash 示例会在导出变量前校验计算值和已有输入值。Docker tag 最长 128 个字符，不能含 `+`；显式 `--tag` 仍按 SemVer 接受输入，用作镜像 tag 前也必须校验。每次流水线只计算一次版本，并在后续步骤复用。

catmit 自身的 GoReleaser 发布配置会自动标记预发布，并跳过预发布的 Homebrew 更新。


### 清空远端标签

`catmit tag delete-all --dry-run` 预览推送目标上的全部标签，包括不符合语义化版本格式的标签。
`catmit tag delete-all --force` 无需确认直接删除，保留本地标签及所有分支。
默认使用 `--remote origin --jobs 4`，可调整远端和并发推送数。
各批次独立执行，可能部分成功。执行后会重新检查远端，若有残留则列出标签并返回错误。

### CI 代码准备与制品版本

`catmit tag ci` 把代码准备、版本选择和可选的业务构建组合为一步。它不创建或推送 Git tag，不调用 LLM，不读取项目配置。请先在构建节点安装包含此子命令的 catmit；安装、下载失败不属于命令内部的兜底范围。

优先级直接写进 CLI：

```sh
catmit tag ci --provider bk-ci \
    --version-order webhook-tag,env,history,timestamp \
    --version-env ZHIYAN_PKG_VERSION --checkout -- sh build.sh
```

| 来源 | 何时使用 / 继续 |
| --- | --- |
| `webhook-tag` | `BK_CI_REPO_GIT_WEBHOOK_TAG_NAME` 非空即使用，即使已有上游版本变量 |
| `env` | 读取 `--version-env` 指定的变量，非空即使用；默认变量名 `CATMIT_VERSION` |
| `history` | 复用 `tag --print` 的历史算法；失败或为空时尝试下一个来源 |
| `timestamp` | 使用 `--timezone`（默认 `Asia/Shanghai`）生成 `YYYYMMDDHHmmss` |

默认顺序也是 `webhook-tag,env,history,timestamp`，建议流水线显式写出。来源可以省略或重排，不能重复；命中后立即停止。没有 `timestamp` 就不会隐式兜底，所有来源耗尽则失败。非空但非法的输入直接报错，不会被低优先级来源覆盖。版本值不要求 SemVer，但必须无首尾空白、单行且无控制字符；若用于 Docker tag，仍需自行按目标格式校验。

`--provider bk-ci` 只负责读取蓝盾触发变量（`BK_CI_START_TYPE`、`BK_CI_REPO_GIT_WEBHOOK_EVENT_TYPE`、`BK_CI_REPO_GIT_WEBHOOK_TAG_NAME`）；业务变量名由 `--version-env` 指定。`--checkout` 在 webhook tag 非空时从远程解析 commit，再检出 detached HEAD，不信任陈旧的本地同名 tag，不强制覆盖工作区。非 tag 触发保持 HEAD；未指定 `--checkout` 时由流水线负责检出正确提交。检出独立于来源顺序，即使 `env` 排在前面，也会准备 webhook tag 对应的代码。

触发摘要按 `BK_CI_START_TYPE` 映射：

| 值 | 摘要 |
| --- | --- |
| `MANUAL` | `manual` 手动触发 |
| `WEB_HOOK` | `webhook(TAG_PUSH)` / `webhook(PUSH)` / `webhook(MR)`，未知事件保留事件名 |
| `TIME_TRIGGER` | `schedule` 定时触发 |
| `PIPELINE` | `pipeline` 子流水线 |
| `SERVICE` | `service` 服务调用 |
| `REMOTE` | `remote` 远程触发 |
| 空、未设置或无法识别的值 | `manual` 手动触发 |

触发类型统一兜底为 `manual`，包括本地执行未注入变量的情况。触发方式与版本来源独立：手动触发也可以使用上游变量、历史计算或时间戳。

只有尝试 `history` 时才要求完整历史，浅克隆会自动补全；远程操作受 `--timeout`（默认每次 30 秒）限制，远程由 `--remote` 指定（默认 `origin`）。`--bump`、`--initial`、`--pre`、`--release`、`--notimestamp`、`--long-timestamp` 仅影响 `history`；`--timezone` 同时影响历史版本和时间戳来源。显式 `--pre` 与 `--release` 互斥。

**同一步准备并构建：**

```sh
#!/bin/sh
set -eu
cd "${{ci.workspace}}/storage-aiops/storage-aiops"

zhiyan_pkg_version=$(
    catmit tag ci \
        --provider bk-ci \
        --version-order webhook-tag,env,history,timestamp \
        --version-env ZHIYAN_PKG_VERSION \
        --checkout \
        --timezone Asia/Shanghai \
        -- sh build.sh
)
setEnv "ZHIYAN_PKG_VERSION" "$zhiyan_pkg_version" >&2
```

版本在构建前仅确定一次，向构建进程同时注入 `CATMIT_VERSION` 和指定业务变量。`--` 后按参数直接执行命令，需要 Shell 语法时显式使用 `sh -c '...'`。构建失败保留命令退出码，不输出成功版本；构建改变 HEAD 也会拒绝输出版本。

**仅准备代码和版本，后续步骤自行构建：**

```sh
#!/bin/sh
set -eu
cd "${{ci.workspace}}"

zhiyan_pkg_version=$(
    catmit tag ci \
        --provider bk-ci \
        --version-order webhook-tag,env,history,timestamp \
        --version-env ZHIYAN_PKG_VERSION \
        --checkout \
        --timezone Asia/Shanghai
)
setEnv "ZHIYAN_PKG_VERSION" "$zhiyan_pkg_version" >&2
```

`setEnv` 由蓝盾 Shell 环境提供，用于后续步骤。若当前 Shell 还要执行构建，先 `export ZHIYAN_PKG_VERSION="$zhiyan_pkg_version"`。换节点或重新 checkout 时，还需检出本次相同的完整 commit SHA；后续步骤复用版本，不再计算。

进度、完整构建 stdout/stderr 和末尾一次中文摘要全部实时进入 stderr；`$(...)` 只捕获成功时的一行版本。准备或构建失败时 stdout 为空；取消、检出失败或构建失败不触发版本兜底。摘要包含策略、命中来源和完整提交，示例：

```text
[checkout] tag v1.2.4 → a1b2c3d4e5f6
[version] v1.2.4（webhook-tag）
[build] 开始执行：sh build.sh
这里实时显示业务构建日志……
[build] detached @ a1b2c3d4e5f6  完成
  版本摘要
  触发  webhook(TAG_PUSH)  TAG 推送
  策略  webhook-tag > env > history > timestamp; env=ZHIYAN_PKG_VERSION
  版本  v1.2.4
  来源  webhook-tag（来自 tag 推送）
  代码  detached @ a1b2c3d4e5f6
  提交  a1b2c3d4e5f6012345678901234567890123456789
```

与 `--print` 一样，该命令不保留版本，不推进远程预发布序号，也不保证并发构建唯一。时间戳精度为秒；制品禁止覆盖时需另行确定唯一编号策略。

### Pull Request 创建
```bash
# 创建带有 AI 生成描述的 pull request
catmit pr

# 创建草稿 PR
catmit pr --draft

# 指定远程仓库和基础分支
catmit pr --remote upstream --base develop

# 跳过模板使用
catmit pr --template=false

# 检查所有 git 远程仓库的认证状态
catmit check-auth
```

**支持的 PR 平台：**
-  GitHub（通过 `gh` CLI）
-  GitLab（通过 `glab` CLI）
-  Gitea（通过 `tea` CLI）

**要求：**
- GitHub：必须安装并认证 `gh` CLI
  - 安装：`brew install gh` 或访问 [cli.github.com](https://cli.github.com)
  - 认证：`gh auth login`
- GitLab：必须安装并认证 `glab` CLI
  - 安装：`brew install glab` 或访问 [gitlab.com/gitlab-org/cli](https://gitlab.com/gitlab-org/cli)
  - 认证：`glab auth login`
- Gitea：必须安装并认证 `tea` CLI
  - 安装：`brew install tea` 或访问 [gitea.com/gitea/tea](https://gitea.com/gitea/tea)
  - 认证：`tea login add`

### PR 模板支持

catmit 支持仓库模板和自定义配置模板：

**仓库模板位置**（自动检测）：
1. `.github/pull_request_template.md`
2. `.github/PULL_REQUEST_TEMPLATE.md`
3. `docs/pull_request_template.md`
4. `PULL_REQUEST_TEMPLATE.md`

**自定义模板支持**：
catmit 会自动从标准仓库位置（`.github/pull_request_template.md` 等）检测 PR 模板并在创建拉取请求时使用。

**功能特性**：
-  自动检测 PR 模板文件
-  模板变量替换：
  - `{{.CommitMessage}}` - 生成的提交信息
  - `{{.Branch}}` - 当前分支名
  - `{{.BaseBranch}}` - 目标基础分支
  - `{{.Date}}` - 当前日期
-  如需禁用可使用 `--pr-template=false`

**模板示例**：
```markdown
## 描述
{{.CommitMessage}}

## 变更类型
- [ ] Bug 修复
- [ ] 新功能
- [ ] 破坏性变更

## 测试
- [ ] 本地测试通过
- [ ] 已添加新测试

分支：{{.Branch}} → {{.BaseBranch}}
```

### 高级 PR 选项

catmit 提供对拉取请求创建的全面控制：

**所有 PR 标志：**
```bash
# 使用所有选项创建 PR
catmit pr \
  --remote upstream \
  --base develop \
  --draft \
  --provider github

# 先生成提交信息，然后创建 PR
catmit --yes  # 使用 AI 生成的信息提交
catmit pr     # 为已提交的更改创建 PR
```

**Fork 工作流支持：**
```bash
# 在 fork 上工作？推送到 origin 并创建 PR 到 upstream
git remote -v  # origin（你的 fork），upstream（原始仓库）
catmit pr --remote upstream

# 或使用简写
catmit pr -r upstream
```

**多远程场景：**
```bash
# 列出所有远程仓库及其提供商
catmit check-auth

# 创建 PR 到特定远程
catmit pr --remote company

# 为已存在的分支创建 PR
catmit pr  # 如果分支已存在，将创建 PR 而不推送
```

**提供商检测：**
- 从 git 远程 URL 自动检测
- 通过 `~/.config/catmit/providers.yaml` 映射自定义主机
- 需要时使用 `--provider` 覆盖
- 支持 GitHub 企业版和自托管 GitLab

### 交互式演示
```
$ catmit
 正在分析仓库...
 正在处理 3 个暂存文件...
 正在生成提交信息...

┌─ 生成的提交信息 ─────────────────────────────────────────────┐
│ feat(auth): 实现 GitHub OAuth2 集成                        │
│                                                             │
│ - 添加 GitHub OAuth2 提供商和作用域配置                      │
│ - 实现安全的加密令牌存储                                     │
│ - 添加从 GitHub API 同步用户资料功能                         │
│ - 更新登录流程以支持 OAuth2 重定向                           │
│                                                             │
│ Resolves #145                                              │
└─────────────────────────────────────────────────────────────┘

 提交这个信息吗？ [Y/n]: y
 提交成功！
```

## 工作原理

1. ** 仓库分析**: 扫描最近的提交、分支信息和当前暂存的变更
2. ** 智能上下文构建**: 
   - 基于变更重要性的智能文件优先级排序
   - 大型差异的 Token 预算管理
   - 未跟踪文件分析和包含
   - 并发 Git 操作优化性能
3. ** AI 生成**: 将优化后的上下文发送给你选择的 LLM 提供商进行智能信息生成
4. ** 质量保证**: 验证规范化提交格式并提供交互式审查
5. ** 智能提交**: 使用生成的信息执行 git commit

### 高级特性

**智能变更分析：**
- **文件优先级评分**：自动优先处理重要文件（配置、主文件、测试）而非次要文件
- **Token 预算管理**：智能截断大型差异以适应 LLM 上下文限制，同时保留关键信息
- **未跟踪文件支持**：在分析中包含新文件以生成全面的提交信息
- **变更规模检测**：将变更分类为小型/中型/大型以指导提交信息详细程度
- **建议提交前缀**：AI 根据变更建议适当的规范化提交类型（feat/fix/docs/refactor）

## 前后对比示例

### 使用 catmit 之前（手动）
```bash
git commit -m "修复bug"
git commit -m "更新东西"
git commit -m "变更"
git commit -m "wip"
```

### 使用 catmit 之后（AI 生成）
```bash
fix(auth): 解决令牌验证竞态条件

- 添加互斥锁防止并发令牌刷新
- 更新过期令牌的错误处理
- 改进边缘情况的测试覆盖率

Closes #123
```

```bash
feat(ui): 添加支持系统偏好检测的深色模式切换

- 实现带 localStorage 持久化的主题上下文
- 添加 CSS 变量进行一致的颜色管理
- 创建带平滑过渡的切换组件
- 支持系统偏好自动检测

Resolves #89
```

## 开发

### 前置要求
- Go 1.22+
- Git
- LLM API 密钥（推荐 DeepSeek）

### 从源码构建
```bash
git clone https://github.com/penwyp/catmit.git
cd catmit
make build
```

### 运行测试
```bash
# 运行所有测试
make test

# 运行覆盖率测试
go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out

# 运行端到端测试
make e2e

# 代码检查
make lint
```

### 项目结构
```
catmit/
├── pkg/           # 公共包
│   ├── gitinfo/   # Git 操作和数据收集
│   ├── llm/       # LLM 提供商客户端，支持 OpenAI 兼容
│   └── prompt/    # 提示模板构建器，支持多语言
├── internal/      # 内部包
│   ├── app/       # 应用程序依赖和提供者
│   ├── cli/       # CLI 工具检测和管理
│   ├── config/    # YAML 配置管理
│   ├── errors/    # 自定义错误类型
│   ├── git/       # Git 操作（提交、推送、暂存）
│   ├── pr/        # Pull request 创建逻辑
│   ├── provider/  # Git 提供商检测（GitHub、GitLab）
│   ├── squash/    # 提交压缩功能
│   ├── template/  # PR 模板管理
│   ├── ui/        # Bubble Tea TUI 组件
│   └── workflow/  # 工作流编排
├── cmd/           # Cobra CLI 命令
├── test/e2e/      # 端到端测试
└── docs/          # 文档
```

## 安全

- **API 密钥**: 永远不要将 API 密钥提交到仓库中。使用环境变量或安全的密钥管理。
- **代码隐私**: 只有 git 差异会发送给 LLM 提供商，不是你的整个代码库。
- **网络**: 所有 API 调用都使用 HTTPS 加密。

## 贡献

我们欢迎贡献！详情请查看我们的 [贡献指南](CONTRIBUTING.md)。

1. Fork 仓库
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 进行更改并添加测试
4. 确保测试通过 (`make test`)
5. 使用 catmit 提交 (`catmit`)
6. 推送到分支 (`git push origin feature/amazing-feature`)
7. 开启 Pull Request

## 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 致谢

- [DeepSeek](https://www.deepseek.com/) 提供出色的 AI 能力
- [OpenAI](https://openai.com/) 开创了 API 标准
- [火山引擎](https://www.volcengine.com/) 提供可靠的云 AI 服务
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) 提供出色的 TUI 框架
- [Cobra](https://github.com/spf13/cobra) 提供 CLI 框架
- [Conventional Commits](https://www.conventionalcommits.org/) 提供提交标准

---

<div align="center">
  用 ❤️ 制作，作者 <a href="https://github.com/penwyp">penwyp</a>
  
  如果 catmit 对你有帮助，请考虑给它一个 ⭐！
</div>
