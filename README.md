# ai-diff-guard

**Local Git Diff Risk Scanner CLI | Offline | Zero External API | Single Binary**

**本地 Git Diff 风险扫描 CLI | 离线运行 | 零外部 API | 单二进制分发**

---

> Scan `git diff` with rule-based analysis + risk scoring. Intercept high-risk changes before commit/push. No network, no AI model, install and use immediately.
>
> 对 `git diff` 做规则扫描 + 风险评分，在 commit/push 前拦截高风险变更。不联网，不调模型，装上就用。

---

## Table of Contents / 目录

- [Features / 功能特性](#features--功能特性)
- [Quick Start / 快速开始](#quick-start--快速开始)
- [Usage Examples / 使用示例](#usage-examples--使用示例)
- [CLI Reference / 命令参考](#cli-reference--命令参考)
- [Built-in Rules / 内置规则](#built-in-rules--内置规则)
- [Configuration / 配置文件](#configuration--配置文件)
- [Git Hook Integration / Git Hook 集成](#git-hook-integration--git-hook-集成)
- [CI/CD Integration / CI/CD 集成](#cicd-integration--cicd-集成)
- [Exit Codes / 退出码](#exit-codes--退出码)
- [Project Structure / 项目结构](#project-structure--项目结构)
- [Building from Source / 从源码构建](#building-from-source--从源码构建)
- [Contributing / 贡献](#contributing--贡献)
- [License / 许可证](#license--许可证)

---

## Features / 功能特性

| Feature | Description |
|---------|-------------|
| Fully offline / 完全离线 | No external API calls. All logic runs locally. / 不调用任何外部 API，所有逻辑本地完成 |
| Single binary / 单二进制 | Compiled Go binary, zero runtime dependencies. / Go 编译单文件，无运行时依赖 |
| 15 built-in rules / 15 条内置规则 | Path glob + content regex + change scale detection. / 路径 glob + 内容正则 + 变更规模检测 |
| Risk scoring / 风险评分 | 0-100 score with configurable threshold. / 0-100 分值，阈值可配置 |
| Git hook ready / Git Hook 就绪 | One command to install pre-commit / pre-push hook. / 一条命令安装 pre-commit/pre-push hook |
| CI/CD friendly / CI/CD 友好 | JSON output + exit codes for pipeline integration. / JSON 输出 + 退出码，方便流水线集成 |
| Configurable / 可配置 | YAML config to enable/disable rules, adjust scores. / YAML 配置启用/禁用规则、调整分值 |

---

## Quick Start / 快速开始

### Install / 安装

**From source / 从源码安装：**

```bash
git clone https://github.com/jfwang/ai-diff-guard.git
cd ai-diff-guard
go build -o ai-diff-guard .
sudo mv ai-diff-guard /usr/local/bin/
```

**Verify / 验证安装：**

```bash
ai-diff-guard version
# ai-diff-guard v0.1.0
```

### First Scan / 第一次扫描

```bash
# Scan staged changes (default)
# 扫描暂存区变更（默认）
ai-diff-guard scan

# Scan a commit range
# 扫描提交区间
ai-diff-guard scan --range HEAD~3..HEAD

# Scan a diff file
# 扫描 diff 文件
ai-diff-guard scan --diff-file changes.diff
```

### Install Git Hook / 安装 Git Hook

```bash
# Install pre-commit hook (one command)
# 一键安装 pre-commit hook
ai-diff-guard install-hook
```

From now on, every `git commit` will be automatically scanned.

从此每次 `git commit` 都会自动扫描。

---

## Usage Examples / 使用示例

### Example 1: High Risk - Security Issues / 示例 1：高风险 - 安全问题

```bash
$ ai-diff-guard scan
```

```
ai-diff-guard scan result
═════════════════════════

Risk Score: 100/100    Status: FAIL (threshold: 70)
Files: 3    Additions: +5    Deletions: -2

Hits (6 rules matched):
──────────────────────

  [CRITICAL] SEC_HARDCODED_SECRET (25 pts)
    src/main/java/com/app/auth/UserService.java:11
    │ String password = su********************";
    → Action: check_secrets

  [CRITICAL] SEC_PERMIT_ALL (25 pts)
    src/main/java/com/app/SecurityConfig.java:42
    │ .authorizeRequests().anyRequest().permitAll()
    → Action: security_review

  [CRITICAL] SEC_TLS_SKIP (25 pts)
    pkg/client/http.go:18
    │ InsecureSkipVerify: true,
    → Action: security_review

  [HIGH] PATH_AUTH (15 pts)
    src/main/java/com/app/auth/UserService.java
    → Action: security_review

  [HIGH] SEC_LOG_SENSITIVE (15 pts)
    src/main/java/com/app/auth/UserService.java:12
    │ logger.info("token=" + password);
    → Action: check_secrets

  [LOW] SEC_TODO_HACK (3 pts)
    src/main/java/com/app/SecurityConfig.java:43
    │ // TODO: fix this before production
    → Action: review_before_merge

Suggested Actions:
  [ ] Run security review on flagged files
  [ ] Check for exposed secrets/credentials
  [ ] Review TODOs/FIXMEs before merge
```

> The scan detected hardcoded secrets, disabled TLS verification, and overly permissive access control. Commit blocked (exit 1).
>
> 扫描检测到硬编码密钥、关闭 TLS 校验和过度开放的权限控制。提交被阻止（exit 1）。

### Example 2: Clean - No Risk / 示例 2：无风险 - 全部通过

```bash
$ ai-diff-guard scan --range HEAD~1..HEAD
```

```
ai-diff-guard scan result
═════════════════════════

Risk Score:   0/100    Status: PASS (threshold: 70)
Files: 1    Additions: +2    Deletions: -0

No rules matched. All clear.
```

### Example 3: JSON Output for CI/CD / 示例 3：JSON 输出用于 CI/CD

```bash
$ ai-diff-guard scan --diff-file migration.diff --format json
```

```json
{
  "version": "0.1.0",
  "status": "pass",
  "risk_score": 20,
  "threshold": 70,
  "summary": {
    "files_changed": 1,
    "additions": 400,
    "deletions": 0
  },
  "hits": [
    {
      "rule_id": "PATH_DB_MIGRATION",
      "severity": "medium",
      "score": 10,
      "file": "db/migrations/20260311_add_index.sql",
      "line": null,
      "evidence": "path matched: **/migrations/**",
      "actions": ["backup_db", "run_tests"]
    },
    {
      "rule_id": "SCALE_FILE_TOO_LARGE",
      "severity": "medium",
      "score": 10,
      "file": "db/migrations/20260311_add_index.sql",
      "line": null,
      "evidence": "400 lines changed (threshold: 300)",
      "actions": ["split_changes"]
    }
  ],
  "actions": ["backup_db", "run_tests", "split_changes"]
}
```

---

## CLI Reference / 命令参考

### `ai-diff-guard scan`

Scan git diff for risk patterns.

扫描 git diff 中的风险模式。

```
ai-diff-guard scan [flags]
```

| Flag | Type | Default | Description / 说明 |
|------|------|---------|--------------------|
| *(no flag)* | - | - | Scan `git diff --staged` / 扫描暂存区 |
| `--range` | string | - | Commit range, e.g. `HEAD~3..HEAD` / 提交区间 |
| `--diff-file` | path | - | Path to a diff file / diff 文件路径 |
| `--threshold` | int | `70` | Risk score threshold 0-100 / 风险阈值 |
| `--format` | enum | `text` | Output format: `text` / `json` / 输出格式 |
| `--config` | path | `.ai-diff-guard.yaml` | Config file path / 配置文件路径 |
| `--fail-on` | enum | - | Fail on severity: `critical` / `high` / `medium` / `low` / 按等级失败 |

**Input priority / 输入优先级：** `--diff-file` > `--range` > `git diff --staged`

### `ai-diff-guard rules list`

List all built-in rules. / 列出所有内置规则。

```bash
$ ai-diff-guard rules list
```

```
RULE_ID               SEVERITY  SCORE  DESCRIPTION
---------------       --------  -----  ----------------------------------------
PATH_AUTH             HIGH      15     Authentication/authorization module modified
PATH_CRYPTO           HIGH      15     Crypto/certificate files modified
PATH_DB_MIGRATION     MEDIUM    10     Database migration files changed
PATH_CI_CD            MEDIUM    10     CI/CD configuration modified
PATH_DEPLOY           MEDIUM    10     Deployment/container configuration modified
PATH_BUILD            LOW       5      Build/dependency configuration modified
SEC_PERMIT_ALL        CRITICAL  25     Permission escalation (permitAll/allow all)
SEC_TLS_SKIP          CRITICAL  25     TLS/certificate verification disabled
SEC_HARDCODED_SECRET  CRITICAL  25     Suspected hardcoded secret/password
SEC_EMPTY_CATCH       MEDIUM    8      Empty catch block (swallowed exception)
SEC_EVAL              HIGH      15     Dynamic code execution (eval/exec)
SEC_TODO_HACK         LOW       3      TODO/HACK/FIXME marker left in code
SEC_LOG_SENSITIVE     HIGH      15     Sensitive info in log output
SCALE_FILE_TOO_LARGE  MEDIUM    10     Single file has too many changed lines
SCALE_TOO_MANY_FILES  MEDIUM    10     Too many files changed
```

### `ai-diff-guard install-hook`

Install/uninstall git hook for automatic scanning.

安装/卸载 git hook 以实现自动扫描。

```
ai-diff-guard install-hook [flags]
```

| Flag | Type | Default | Description / 说明 |
|------|------|---------|--------------------|
| `--type` | enum | `pre-commit` | Hook type: `pre-commit` / `pre-push` / Hook 类型 |
| `--uninstall` | bool | `false` | Remove the hook / 卸载 hook |

```bash
# Install pre-commit hook / 安装 pre-commit hook
ai-diff-guard install-hook

# Install pre-push hook / 安装 pre-push hook
ai-diff-guard install-hook --type pre-push

# Uninstall / 卸载
ai-diff-guard install-hook --uninstall
```

### `ai-diff-guard version`

Print the version. / 输出版本号。

```bash
$ ai-diff-guard version
ai-diff-guard v0.1.0
```

---

## Built-in Rules / 内置规则

### Risk Scoring / 风险评分机制

```
total_score = sum(score of each matched rule hit)
final_score = min(total_score, 100)    // clamped to 100
```

- Same rule hitting multiple times in the same file: scores accumulate.
- Same rule hitting across different files: scores accumulate separately.

- 同一规则在同一文件中多次命中：每次命中累加分数。
- 同一规则在不同文件中命中：分别累加。

### Severity Levels / 严重等级

| Severity | Description / 说明 |
|----------|---------------------|
| `critical` | Almost certainly requires human review / 几乎必须人工 review |
| `high` | Strongly recommended for review / 强烈建议 review |
| `medium` | Worth attention / 建议关注 |
| `low` | Informational / 信息性提示 |

### PathRule (6 rules / 6 条)

Matches file paths using glob patterns. / 使用 glob 模式匹配文件路径。

| Rule ID | Severity | Score | Glob Patterns | Description / 说明 |
|---------|----------|-------|---------------|---------------------|
| `PATH_AUTH` | HIGH | 15 | `**/auth/**`, `**/security/**`, `**/acl/**` | Auth module modified / 认证模块被修改 |
| `PATH_CRYPTO` | HIGH | 15 | `**/crypto/**`, `**/cert/**`, `**/ssl/**`, `**/tls/**` | Crypto files modified / 加密文件被修改 |
| `PATH_DB_MIGRATION` | MEDIUM | 10 | `**/migration/**`, `**/migrations/**`, `**/db/**` | DB migration changed / 数据库迁移变更 |
| `PATH_CI_CD` | MEDIUM | 10 | `.github/workflows/**`, `Jenkinsfile`, `.gitlab-ci.yml`, `.circleci/**` | CI/CD config modified / CI/CD 配置被修改 |
| `PATH_DEPLOY` | MEDIUM | 10 | `Dockerfile`, `docker-compose*.yml`, `k8s/**`, `**/helm/**` | Deploy config modified / 部署配置被修改 |
| `PATH_BUILD` | LOW | 5 | `pom.xml`, `build.gradle*`, `package.json`, `go.mod`, `Cargo.toml`, `requirements*.txt` | Build config modified / 构建配置被修改 |

### RegexRule (7 rules / 7 条)

Scans **added lines** (`+` lines in diff) with regex. / 使用正则扫描 diff 中的**新增行**（`+` 行）。

| Rule ID | Severity | Score | Pattern | Description / 说明 |
|---------|----------|-------|---------|---------------------|
| `SEC_PERMIT_ALL` | CRITICAL | 25 | `permitAll\|allowAll\|chmod 777` | Permission escalation / 权限放大 |
| `SEC_TLS_SKIP` | CRITICAL | 25 | `InsecureSkipVerify: true` etc. | TLS verification disabled / TLS 校验被关闭 |
| `SEC_HARDCODED_SECRET` | CRITICAL | 25 | `password\|secret\|api_key = "..."` | Hardcoded secrets / 硬编码密钥 |
| `SEC_EMPTY_CATCH` | MEDIUM | 8 | `catch(...) {}` | Empty catch block / 空 catch 块 |
| `SEC_EVAL` | HIGH | 15 | `eval()\|exec()` | Dynamic code execution / 动态代码执行 |
| `SEC_TODO_HACK` | LOW | 3 | `TODO\|HACK\|FIXME\|XXX` | TODO/HACK markers / 遗留标记 |
| `SEC_LOG_SENSITIVE` | HIGH | 15 | `log(... token\|secret\|password)` | Sensitive info in logs / 日志中打印敏感信息 |

### ScaleRule (2 rules / 2 条)

Detects large-scale changes by line count and file count. / 通过行数和文件数检测大规模变更。

| Rule ID | Severity | Score | Threshold / 阈值 | Description / 说明 |
|---------|----------|-------|-------------------|---------------------|
| `SCALE_FILE_TOO_LARGE` | MEDIUM | 10 | Single file > 300 lines changed / 单文件变更超 300 行 | File too large / 单文件变更过多 |
| `SCALE_TOO_MANY_FILES` | MEDIUM | 10 | Total files > 20 / 变更文件超 20 个 | Too many files / 文件数过多 |

---

## Configuration / 配置文件

Default path: `.ai-diff-guard.yaml` in the project root. If the file does not exist, all built-in defaults are used silently.

默认路径：项目根目录 `.ai-diff-guard.yaml`。文件不存在时静默使用内置默认值。

```yaml
# .ai-diff-guard.yaml

# Global risk score threshold (0-100)
# 全局风险阈值（0-100）
threshold: 70

# Ignore paths (these files skip all rule scanning)
# 全局忽略路径（这些文件不参与任何规则扫描）
ignore_paths:
  - "vendor/**"
  - "node_modules/**"
  - "**/*_test.go"
  - "**/*.min.js"

# Rule overrides / 规则覆盖
rules:
  # Disable a rule / 禁用某条规则
  SEC_TODO_HACK:
    enabled: false

  # Adjust score / 调整分值
  SEC_EMPTY_CATCH:
    score: 15

  # Adjust ScaleRule threshold / 调整 ScaleRule 阈值
  SCALE_FILE_TOO_LARGE:
    params:
      max_lines: 500

  SCALE_TOO_MANY_FILES:
    params:
      max_files: 30
```

**Behavior / 行为说明：**

| Scenario / 场景 | Behavior / 行为 |
|------------------|-----------------|
| Config file not found / 配置文件不存在 | Use defaults silently / 静默使用默认值 |
| YAML parse error / YAML 格式错误 | Print error + file path, exit 2 / 输出错误信息，exit 2 |
| Unknown `rule_id` / 未知 rule_id | Print warning, continue scanning / 输出 warning，继续扫描 |
| `enabled: false` | Rule skipped from scanning and scoring / 规则不参与扫描和计分 |

---

## Git Hook Integration / Git Hook 集成

### Install / 安装

```bash
# Pre-commit hook (default) / pre-commit hook（默认）
ai-diff-guard install-hook

# Pre-push hook / pre-push hook
ai-diff-guard install-hook --type pre-push
```

The tool writes the following into `.git/hooks/pre-commit`:

该工具会将以下内容写入 `.git/hooks/pre-commit`：

```bash
#!/bin/sh

# >>> ai-diff-guard hook >>>
ai-diff-guard scan --threshold 70
# <<< ai-diff-guard hook <<<
```

- If a hook file already exists, content is **appended** (not overwritten).
- 如果 hook 文件已存在，内容会被**追加**（不会覆盖）。

### Uninstall / 卸载

```bash
ai-diff-guard install-hook --uninstall
```

Only removes content between the `ai-diff-guard` markers. Other hooks are preserved.

仅移除 `ai-diff-guard` 标记之间的内容，其他 hook 内容保持不变。

---

## CI/CD Integration / CI/CD 集成

### GitHub Actions

```yaml
# .github/workflows/diff-guard.yml
name: diff-guard
on: [pull_request]
jobs:
  scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - name: Install ai-diff-guard
        run: |
          curl -sL https://github.com/jfwang/ai-diff-guard/releases/latest/download/ai-diff-guard-linux-amd64 \
            -o /usr/local/bin/ai-diff-guard
          chmod +x /usr/local/bin/ai-diff-guard

      - name: Scan PR diff
        run: |
          ai-diff-guard scan \
            --range origin/main..HEAD \
            --threshold 70 \
            --format json
```

### Parse JSON in CI / 在 CI 中解析 JSON

```bash
# Get risk score with jq / 用 jq 获取风险分
SCORE=$(ai-diff-guard scan --format json | jq '.risk_score')
echo "Risk score: $SCORE"

# Check status / 检查状态
STATUS=$(ai-diff-guard scan --format json | jq -r '.status')
if [ "$STATUS" = "fail" ]; then
  echo "Risk threshold exceeded!"
  exit 1
fi
```

---

## Exit Codes / 退出码

| Code | Meaning / 含义 | Trigger / 触发条件 |
|------|----------------|---------------------|
| `0` | **PASS** | Risk score <= threshold AND no `--fail-on` match / 风险分 <= 阈值且未命中 `--fail-on` 等级 |
| `1` | **FAIL** | Risk score > threshold OR `--fail-on` severity matched / 风险分 > 阈值或命中 `--fail-on` 指定等级 |
| `2` | **ERROR** | Git unavailable, diff parse failure, config error, invalid args / git 不可用、解析失败、配置错误、参数非法 |

---

## Project Structure / 项目结构

```
ai-diff-guard/
├── cmd/
│   ├── root.go              # Cobra root command / 根命令
│   ├── scan.go              # scan subcommand / scan 子命令
│   ├── rules.go             # rules list subcommand / rules list 子命令
│   ├── hook.go              # install-hook subcommand / install-hook 子命令
│   └── version.go           # version subcommand / version 子命令
├── internal/
│   ├── diff/
│   │   ├── parser.go        # Unified diff parser / diff 解析器
│   │   └── parser_test.go
│   ├── engine/
│   │   ├── engine.go        # Rule engine: load, scan, score / 规则引擎
│   │   ├── engine_test.go
│   │   ├── path_rule.go     # PathRule (glob matching) / 路径规则
│   │   ├── path_rule_test.go
│   │   ├── regex_rule.go    # RegexRule (content regex) / 正则规则
│   │   └── scale_rule.go    # ScaleRule (change size) / 规模规则
│   ├── config/
│   │   └── config.go        # YAML config loader / 配置加载
│   ├── output/
│   │   ├── text.go          # Text output formatter / 文本输出
│   │   └── json.go          # JSON output formatter / JSON 输出
│   └── rules/
│       └── defaults.go      # 15 default rule definitions / 默认规则定义
├── main.go                  # Entry point / 入口
├── go.mod
├── go.sum
├── .ai-diff-guard.yaml      # Example config / 示例配置
└── README.md
```

---

## Building from Source / 从源码构建

**Prerequisites / 前置条件：**

- Go 1.21+ ([golang.org](https://golang.org/dl/))

```bash
# Clone / 克隆
git clone https://github.com/jfwang/ai-diff-guard.git
cd ai-diff-guard

# Build / 构建
go build -o ai-diff-guard .

# Run tests / 运行测试
go test ./...

# Cross-compile examples / 交叉编译示例
GOOS=linux  GOARCH=amd64 go build -o ai-diff-guard-linux-amd64 .
GOOS=darwin GOARCH=arm64 go build -o ai-diff-guard-darwin-arm64 .
GOOS=windows GOARCH=amd64 go build -o ai-diff-guard-windows-amd64.exe .
```

---

## Contributing / 贡献

The easiest way to contribute is by adding or improving rules in `internal/rules/defaults.go`.

最简单的贡献方式是在 `internal/rules/defaults.go` 中新增或改进规则。

**Adding a new rule / 添加新规则：**

```go
// In internal/rules/defaults.go
&engine.RegexRule{
    RuleID:      "SEC_SQL_INJECTION",
    Desc:        "Possible SQL injection",
    Sev:         engine.SeverityCritical,
    Score_:      25,
    Pattern:     regexp.MustCompile(`(?i)fmt\.Sprintf\(.*SELECT.*%s`),
    ActionsList: []string{"security_review"},
    Enabled:     true,
},
```

Three rule types are available / 三种规则类型可用：

| Type | Use When / 适用场景 |
|------|---------------------|
| `PathRule` | Match by file path glob / 按文件路径 glob 匹配 |
| `RegexRule` | Match added lines by regex / 按正则匹配新增行内容 |
| `ScaleRule` | Match by change size threshold / 按变更规模阈值匹配 |

---

## License / 许可证

[MIT](LICENSE)
