<p align="center">
  <h1 align="center">ai-diff-guard</h1>
  <p align="center">本地 Git Diff 风险扫描 CLI | 离线运行 | 零外部 API | 单二进制分发</p>
  <p align="center">
    <a href="README.md">English</a>
    &nbsp;|&nbsp;
    <a href="README_zh.md">中文</a>
  </p>
</p>

---

> 对 `git diff` 做规则扫描 + 风险评分，在 commit/push 前拦截高风险变更。不联网，不调模型，装上就用。

## 目录

- [为什么需要它？](#为什么需要它)
- [功能特性](#功能特性)
- [快速开始](#快速开始)
- [使用示例](#使用示例)
- [命令参考](#命令参考)
- [内置规则](#内置规则)
- [配置文件](#配置文件)
- [Git Hook 集成](#git-hook-集成)
- [CI/CD 集成](#cicd-集成)
- [退出码](#退出码)
- [项目结构](#项目结构)
- [从源码构建](#从源码构建)
- [贡献](#贡献)
- [许可证](#许可证)

---

## 为什么需要它？

团队中最常见的安全事故，往往不是复杂的攻击，而是一些**低级但致命的失误**悄悄混进了代码。

### 凌晨赶工，手滑提交了密钥

```java
// 调试时写的，忘了删
String apiKey = "sk-proj-abc123xyz456...";
```

这东西一旦推到 GitHub 公开仓库，几秒钟就会被爬虫抓走。ai-diff-guard 在你 `git commit` 的瞬间就能拦住它。

### 图省事关掉了 TLS 校验

```go
// "先跑通再说"
InsecureSkipVerify: true
```

开发环境可以，但如果这行代码混在一个大 PR 里上了生产，就是一个中间人攻击的入口。Code Review 的人未必每行都看得到。

### 一个 PR 改了 50 个文件

改着改着就大了。Reviewer 打开一看 50 个文件、2000 行变更，心态直接崩了——大概率走马观花就 Approve 了。ai-diff-guard 会提醒你：*"变更文件数过多，建议拆分。"*

### 有人改了认证模块或 CI/CD 配置

`auth/`、`security/`、`Jenkinsfile`、`Dockerfile` 这些路径下的文件，改一行可能影响全局。但普通的 diff 里它们和改个 README 看起来没区别。ai-diff-guard 会按路径自动标记为高风险。

### 工作流程

```
写代码 → git add → git commit → ai-diff-guard 自动扫描 → 风险高则阻止提交
                                      ↑
                                 这一步是自动的
                                 装了 hook 就不用管
```

它在本地跑 **15 条规则** 扫描你的 diff——不联网，不调模型，不用等：

| 检查什么 | 怎么查 | 举例 |
|----------|--------|------|
| 敏感路径被改了 | 文件路径 glob | `auth/`、`crypto/`、`Dockerfile` |
| 危险代码被加了 | 新增行正则匹配 | 硬编码密码、`permitAll()`、`eval()` |
| 变更规模太大了 | 行数/文件数统计 | 单文件改了 300+ 行、总共改了 20+ 文件 |

### 它不是什么

它**不是** SAST 静态分析工具，不是 AI 代码审查，也不是 SonarQube 的替代品。那些工具做全量代码扫描，而 ai-diff-guard 只看**这次改了什么**——它是提交前的轻量护栏，就像高速公路的护栏不能替代驾驶技术，但能在你走神的时候把你拦住。

### 谁会用到它？

- **个人开发者** — 装个 pre-commit hook，防止自己手滑
- **小团队** — 没有专职安全团队，靠这个兜底基本的安全检查
- **CI/CD 流水线** — PR 自动扫描，风险高的 PR 直接标红，逼着 Reviewer 认真看

---

## 功能特性

| 特性 | 说明 |
|------|------|
| 完全离线 | 不调用任何外部 API，所有逻辑本地完成 |
| 单二进制 | Go 编译单文件，无运行时依赖 |
| 15 条内置规则 | 路径 glob + 内容正则 + 变更规模检测 |
| 风险评分 | 0–100 分值，阈值可配置 |
| Git Hook 就绪 | 一条命令安装 pre-commit / pre-push hook |
| CI/CD 友好 | JSON 输出 + 退出码，方便流水线集成 |
| 可配置 | YAML 配置启用/禁用规则、调整分值 |

---

## 快速开始

### 安装

**从源码安装：**

```bash
git clone https://github.com/jeck5001/ai-diff-guard.git
cd ai-diff-guard
go build -o ai-diff-guard .
sudo mv ai-diff-guard /usr/local/bin/
```

**验证安装：**

```bash
ai-diff-guard version
# ai-diff-guard v0.1.0
```

### 第一次扫描

```bash
# 扫描暂存区变更（默认）
ai-diff-guard scan

# 扫描提交区间
ai-diff-guard scan --range HEAD~3..HEAD

# 扫描 diff 文件
ai-diff-guard scan --diff-file changes.diff
```

### 安装 Git Hook

```bash
ai-diff-guard install-hook
```

从此每次 `git commit` 都会自动扫描。

---

## 使用示例

### 示例 1：高风险 — 安全问题（FAIL）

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

扫描检测到硬编码密钥、关闭 TLS 校验和过度开放的权限控制。提交被阻止（exit 1）。

### 示例 2：无风险 — 全部通过（PASS）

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

### 示例 3：JSON 输出用于 CI/CD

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

## 命令参考

### `ai-diff-guard scan`

扫描 git diff 中的风险模式。

```
ai-diff-guard scan [flags]
```

| Flag | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| *（无 flag）* | - | - | 扫描 `git diff --staged` |
| `--range` | string | - | 提交区间，如 `HEAD~3..HEAD` |
| `--diff-file` | path | - | diff 文件路径 |
| `--threshold` | int | `70` | 风险阈值（0–100） |
| `--format` | enum | `text` | 输出格式：`text` / `json` |
| `--config` | path | `.ai-diff-guard.yaml` | 配置文件路径 |
| `--fail-on` | enum | - | 按等级失败：`critical` / `high` / `medium` / `low` |

**输入优先级：** `--diff-file` > `--range` > `git diff --staged`

### `ai-diff-guard rules list`

列出所有内置规则。

```bash
$ ai-diff-guard rules list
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

安装/卸载 git hook 以实现自动扫描。

```
ai-diff-guard install-hook [flags]
```

| Flag | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `--type` | enum | `pre-commit` | Hook 类型：`pre-commit` / `pre-push` |
| `--uninstall` | bool | `false` | 卸载 hook |

```bash
# 安装 pre-commit hook
ai-diff-guard install-hook

# 安装 pre-push hook
ai-diff-guard install-hook --type pre-push

# 卸载
ai-diff-guard install-hook --uninstall
```

### `ai-diff-guard version`

输出版本号。

```bash
$ ai-diff-guard version
ai-diff-guard v0.1.0
```

---

## 内置规则

### 风险评分机制

```
total_score = sum(每条命中规则的 score)
final_score = min(total_score, 100)    // 上限 100 分
```

- 同一规则在同一文件中多次命中：每次命中累加分数。
- 同一规则在不同文件中命中：分别累加。

### 严重等级

| 等级 | 说明 |
|------|------|
| `critical` | 几乎必须人工 review |
| `high` | 强烈建议 review |
| `medium` | 建议关注 |
| `low` | 信息性提示 |

### PathRule（6 条）

使用 glob 模式匹配文件路径。

| Rule ID | 等级 | 分值 | Glob 模式 | 说明 |
|---------|------|------|-----------|------|
| `PATH_AUTH` | HIGH | 15 | `**/auth/**`, `**/security/**`, `**/acl/**` | 认证/授权模块被修改 |
| `PATH_CRYPTO` | HIGH | 15 | `**/crypto/**`, `**/cert/**`, `**/ssl/**`, `**/tls/**` | 加密/证书文件被修改 |
| `PATH_DB_MIGRATION` | MEDIUM | 10 | `**/migration/**`, `**/migrations/**`, `**/db/**` | 数据库迁移文件变更 |
| `PATH_CI_CD` | MEDIUM | 10 | `.github/workflows/**`, `Jenkinsfile`, `.gitlab-ci.yml`, `.circleci/**` | CI/CD 配置被修改 |
| `PATH_DEPLOY` | MEDIUM | 10 | `Dockerfile`, `docker-compose*.yml`, `k8s/**`, `**/helm/**` | 部署/容器配置被修改 |
| `PATH_BUILD` | LOW | 5 | `pom.xml`, `build.gradle*`, `package.json`, `go.mod`, `Cargo.toml`, `requirements*.txt` | 构建/依赖配置被修改 |

### RegexRule（7 条）

使用正则扫描 diff 中的**新增行**（`+` 行）。

| Rule ID | 等级 | 分值 | 匹配模式 | 说明 |
|---------|------|------|----------|------|
| `SEC_PERMIT_ALL` | CRITICAL | 25 | `permitAll\|allowAll\|chmod 777` | 权限放大 |
| `SEC_TLS_SKIP` | CRITICAL | 25 | `InsecureSkipVerify: true` 等 | TLS/证书校验被关闭 |
| `SEC_HARDCODED_SECRET` | CRITICAL | 25 | `password\|secret\|api_key = "..."` | 疑似硬编码密钥 |
| `SEC_EMPTY_CATCH` | MEDIUM | 8 | `catch(...) {}` | 空 catch 块（吞异常） |
| `SEC_EVAL` | HIGH | 15 | `eval()\|exec()` | 动态代码执行 |
| `SEC_TODO_HACK` | LOW | 3 | `TODO\|HACK\|FIXME\|XXX` | 遗留 TODO/HACK 标记 |
| `SEC_LOG_SENSITIVE` | HIGH | 15 | `log(... token\|secret\|password)` | 日志中打印敏感信息 |

### ScaleRule（2 条）

通过行数和文件数检测大规模变更。

| Rule ID | 等级 | 分值 | 阈值 | 说明 |
|---------|------|------|------|------|
| `SCALE_FILE_TOO_LARGE` | MEDIUM | 10 | 单文件变更超 300 行 | 单文件变更行数过多 |
| `SCALE_TOO_MANY_FILES` | MEDIUM | 10 | 变更文件超 20 个 | 变更文件数过多 |

---

## 配置文件

默认路径：项目根目录 `.ai-diff-guard.yaml`。文件不存在时静默使用内置默认值。

```yaml
# .ai-diff-guard.yaml

# 全局风险阈值（0-100）
threshold: 70

# 全局忽略路径（这些文件不参与任何规则扫描）
ignore_paths:
  - "vendor/**"
  - "node_modules/**"
  - "**/*_test.go"
  - "**/*.min.js"

# 规则覆盖
rules:
  # 禁用某条规则
  SEC_TODO_HACK:
    enabled: false

  # 调整分值
  SEC_EMPTY_CATCH:
    score: 15

  # 调整 ScaleRule 阈值
  SCALE_FILE_TOO_LARGE:
    params:
      max_lines: 500

  SCALE_TOO_MANY_FILES:
    params:
      max_files: 30
```

**行为说明：**

| 场景 | 行为 |
|------|------|
| 配置文件不存在 | 静默使用默认值 |
| YAML 格式错误 | 输出解析错误信息 + 文件路径，exit 2 |
| 未知 rule_id | 输出 warning，继续扫描 |
| `enabled: false` | 该规则不参与扫描和计分 |

---

## Git Hook 集成

### 安装

```bash
# pre-commit hook（默认）
ai-diff-guard install-hook

# pre-push hook
ai-diff-guard install-hook --type pre-push
```

工具会将以下内容写入 `.git/hooks/pre-commit`：

```bash
#!/bin/sh

# >>> ai-diff-guard hook >>>
ai-diff-guard scan --threshold 70
# <<< ai-diff-guard hook <<<
```

- 如果 hook 文件已存在，内容会被**追加**（不会覆盖）。

### 卸载

```bash
ai-diff-guard install-hook --uninstall
```

仅移除 `ai-diff-guard` 标记之间的内容，其他 hook 内容保持不变。

---

## CI/CD 集成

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
          curl -sL https://github.com/jeck5001/ai-diff-guard/releases/latest/download/ai-diff-guard-linux-amd64 \
            -o /usr/local/bin/ai-diff-guard
          chmod +x /usr/local/bin/ai-diff-guard

      - name: Scan PR diff
        run: |
          ai-diff-guard scan \
            --range origin/main..HEAD \
            --threshold 70 \
            --format json
```

### 在 CI 中解析 JSON

```bash
# 用 jq 获取风险分
SCORE=$(ai-diff-guard scan --format json | jq '.risk_score')
echo "风险分: $SCORE"

# 检查状态
STATUS=$(ai-diff-guard scan --format json | jq -r '.status')
if [ "$STATUS" = "fail" ]; then
  echo "风险超过阈值！"
  exit 1
fi
```

---

## 退出码

| 退出码 | 含义 | 触发条件 |
|--------|------|----------|
| `0` | **PASS** | 风险分 <= 阈值，且未命中 `--fail-on` 等级 |
| `1` | **FAIL** | 风险分 > 阈值，或命中 `--fail-on` 指定等级 |
| `2` | **ERROR** | git 不可用、diff 解析失败、配置文件错误、参数非法 |

---

## 项目结构

```
ai-diff-guard/
├── cmd/
│   ├── root.go              # Cobra 根命令
│   ├── scan.go              # scan 子命令
│   ├── rules.go             # rules list 子命令
│   ├── hook.go              # install-hook 子命令
│   └── version.go           # version 子命令
├── internal/
│   ├── diff/
│   │   ├── parser.go        # 统一 diff 解析器
│   │   └── parser_test.go
│   ├── engine/
│   │   ├── engine.go        # 规则引擎：加载、扫描、计分
│   │   ├── engine_test.go
│   │   ├── path_rule.go     # PathRule 实现（glob 匹配）
│   │   ├── path_rule_test.go
│   │   ├── regex_rule.go    # RegexRule 实现（正则匹配）
│   │   └── scale_rule.go    # ScaleRule 实现（规模检测）
│   ├── config/
│   │   └── config.go        # YAML 配置加载
│   ├── output/
│   │   ├── text.go          # 文本格式输出
│   │   └── json.go          # JSON 格式输出
│   └── rules/
│       └── defaults.go      # 15 条默认规则定义
├── main.go                  # 入口
├── go.mod
├── go.sum
└── .ai-diff-guard.yaml      # 示例配置
```

---

## 从源码构建

**前置条件：** Go 1.21+（[golang.org](https://golang.org/dl/)）

```bash
# 克隆
git clone https://github.com/jeck5001/ai-diff-guard.git
cd ai-diff-guard

# 构建
go build -o ai-diff-guard .

# 运行测试
go test ./...

# 交叉编译
GOOS=linux   GOARCH=amd64 go build -o ai-diff-guard-linux-amd64 .
GOOS=darwin  GOARCH=arm64 go build -o ai-diff-guard-darwin-arm64 .
GOOS=windows GOARCH=amd64 go build -o ai-diff-guard-windows-amd64.exe .
```

---

## 贡献

最简单的贡献方式是在 [`internal/rules/defaults.go`](internal/rules/defaults.go) 中新增或改进规则。

**添加新规则：**

```go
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

三种规则类型可用：

| 类型 | 适用场景 |
|------|----------|
| `PathRule` | 按文件路径 glob 匹配 |
| `RegexRule` | 按正则匹配新增行内容 |
| `ScaleRule` | 按变更规模阈值匹配 |

---

## 许可证

[MIT](LICENSE)
