# ai-diff-guard - 最终 PRD

> 本地 Git Diff 风险护栏 CLI | 离线运行 | 零外部 API | Go 实现

---

## 1. 一句话定位

对 `git diff` 做规则扫描 + 风险评分，在 commit/push 前拦截高风险变更。不联网，不调模型，装上就用。

## 2. 核心约束

| 约束 | 说明 |
|------|------|
| 不联网 | 不调用任何外部 API（OpenAI/Brave/SaaS），所有逻辑本地完成 |
| 不做 AST | v0.x 只做 diff 级规则（路径 glob + 内容正则 + 变更规模统计） |
| 少文档 | 只维护 `--help` + README 里 3 个示例，不写长文档 |
| Go 单二进制 | 编译后单文件分发，无运行时依赖 |

---

## 3. CLI 接口规范

### 3.1 `ai-diff-guard scan`

```
ai-diff-guard scan [flags]
```

| Flag | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| (无 flag) | - | - | 扫描 `git diff --staged` |
| `--range` | string | - | 扫描 commit 区间，如 `HEAD~3..HEAD` |
| `--diff-file` | path | - | 扫描离线 diff 文件 |
| `--threshold` | int | `70` | 风险阈值 0-100，超过则 exit 1 |
| `--format` | enum | `text` | 输出格式：`text` / `json` |
| `--config` | path | `.ai-diff-guard.yaml` | 配置文件路径 |
| `--fail-on` | enum | - | 按等级失败：`high` / `medium` / `low`（命中该等级即 exit 1，无视分数） |

**边界条件与失败处理：**

- 无 staged diff 且未指定 `--range`/`--diff-file`：输出提示 `No staged changes found`，exit 0
- `--range` 格式非法或 commit 不存在：输出错误信息，exit 2
- `--diff-file` 文件不存在或不可读：输出错误信息，exit 2
- `--threshold` 超出 0-100：输出错误信息，exit 2
- git 不可用（不在 git 仓库 / git 未安装）：输出错误信息，exit 2
- diff 解析失败（格式损坏）：输出错误信息，exit 2

### 3.2 `ai-diff-guard rules list`

列出所有内置规则。输出列：`RULE_ID | SEVERITY | SCORE | DESCRIPTION`

### 3.3 `ai-diff-guard install-hook`

```
ai-diff-guard install-hook [--type pre-commit|pre-push] [--uninstall]
```

- 默认安装 `pre-commit`
- 检测 `.git/hooks/` 是否已有同名 hook，若有则追加而非覆盖（或提示用户）
- `--uninstall`：移除由本工具写入的 hook 内容

### 3.4 `ai-diff-guard version`

输出版本号，格式：`ai-diff-guard v0.1.0`

---

## 4. 退出码

| Code | 含义 | 触发条件 |
|------|------|----------|
| `0` | PASS | 风险分 <= threshold，且未命中 `--fail-on` 等级 |
| `1` | FAIL | 风险分 > threshold，或命中 `--fail-on` 指定等级 |
| `2` | ERROR | git 不可用、diff 解析失败、配置文件错误、参数非法 |

---

## 5. 风险评分机制

### 5.1 计分方式

```
total_score = sum(每条命中规则的 score)
final_score = min(total_score, 100)   // clamp
```

- 同一规则在同一文件中多次命中：累加（每次命中加一次 score）
- 同一规则在不同文件中命中：分别累加

### 5.2 规则类型

| 类型 | 输入 | 判定方式 |
|------|------|----------|
| `PathRule` | 文件路径 | glob 匹配（如 `**/auth/**`） |
| `RegexRule` | diff 新增行（`+` 行） | 正则匹配 |
| `ScaleRule` | diff 统计信息 | 阈值比较（行数/文件数） |

### 5.3 Severity 等级

| Severity | 含义 |
|----------|------|
| `critical` | 几乎必须人工 review |
| `high` | 强烈建议 review |
| `medium` | 建议关注 |
| `low` | 信息性提示 |

---

## 6. v0.1 默认规则集（15 条）

### PathRule（6 条）

| # | rule_id | 描述 | severity | score | glob 模式 | evidence 展示 | 建议 action |
|---|---------|------|----------|-------|-----------|---------------|-------------|
| 1 | `PATH_AUTH` | 认证/授权模块被修改 | high | 15 | `**/auth/**`, `**/security/**`, `**/acl/**` | 显示匹配的文件路径 | `security_review` |
| 2 | `PATH_CRYPTO` | 加密/证书相关文件被修改 | high | 15 | `**/crypto/**`, `**/cert/**`, `**/ssl/**`, `**/tls/**` | 显示匹配的文件路径 | `security_review` |
| 3 | `PATH_DB_MIGRATION` | 数据库迁移文件变更 | medium | 10 | `**/migration/**`, `**/migrations/**`, `**/db/**` | 显示匹配的文件路径 | `backup_db`, `run_tests` |
| 4 | `PATH_CI_CD` | CI/CD 配置被修改 | medium | 10 | `.github/workflows/**`, `Jenkinsfile`, `.gitlab-ci.yml`, `.circleci/**` | 显示匹配的文件路径 | `review_pipeline` |
| 5 | `PATH_DEPLOY` | 部署/容器配置被修改 | medium | 10 | `Dockerfile`, `docker-compose*.yml`, `k8s/**`, `**/helm/**` | 显示匹配的文件路径 | `review_config` |
| 6 | `PATH_BUILD` | 构建/依赖配置被修改 | low | 5 | `pom.xml`, `build.gradle*`, `package.json`, `go.mod`, `Cargo.toml`, `requirements*.txt` | 显示匹配的文件路径 | `check_deps` |

### RegexRule（7 条）

| # | rule_id | 描述 | severity | score | 正则模式（扫描 `+` 行） | evidence 展示 | 建议 action |
|---|---------|------|----------|-------|--------------------------|---------------|-------------|
| 7 | `SEC_PERMIT_ALL` | 权限放大（permitAll/allow all） | critical | 25 | `(?i)(permitAll|allow\s*All|chmod\s+777)` | 文件名:行号 + 匹配片段 | `security_review` |
| 8 | `SEC_TLS_SKIP` | TLS/证书校验被关闭 | critical | 25 | `(?i)(InsecureSkipVerify\s*[:=]\s*true|verify\s*[:=]\s*false|CURLOPT_SSL_VERIFYPEER\s*,\s*false|checkServerIdentity\s*:\s*\(\))` | 文件名:行号 + 匹配片段 | `security_review` |
| 9 | `SEC_HARDCODED_SECRET` | 疑似硬编码密钥/密码 | critical | 25 | `(?i)(password\|passwd\|secret\|api_key\|apikey\|access_token\|private_key)\s*[:=]\s*["'][^"']{8,}` | 文件名:行号 + 匹配片段（掩码显示值） | `check_secrets` |
| 10 | `SEC_EMPTY_CATCH` | 空 catch 块（吞异常） | medium | 8 | `catch\s*\([^)]*\)\s*\{\s*\}` | 文件名:行号 + 匹配片段 | `add_error_handling` |
| 11 | `SEC_EVAL` | 动态代码执行（eval/exec） | high | 15 | `(?i)\b(eval\|exec)\s*\(` | 文件名:行号 + 匹配片段 | `security_review` |
| 12 | `SEC_TODO_HACK` | 遗留 TODO/HACK/FIXME 标记 | low | 3 | `(?i)(TODO\|HACK\|FIXME\|XXX)\b` | 文件名:行号 + 匹配片段 | `review_before_merge` |
| 13 | `SEC_LOG_SENSITIVE` | 日志中打印敏感信息 | high | 15 | `(?i)(log\|print\|console\.log\|fmt\.Print\|logger)\s*[.(]\s*.*\b(token\|secret\|password\|credential)` | 文件名:行号 + 匹配片段 | `check_secrets` |

### ScaleRule（2 条）

| # | rule_id | 描述 | severity | score | 阈值 | evidence 展示 | 建议 action |
|---|---------|------|----------|-------|------|---------------|-------------|
| 14 | `SCALE_FILE_TOO_LARGE` | 单文件变更行数过多 | medium | 10 | 单文件新增+修改 > 300 行 | 文件名 + 变更行数 | `split_changes` |
| 15 | `SCALE_TOO_MANY_FILES` | 变更文件数过多 | medium | 10 | 变更文件数 > 20 | 文件总数 | `split_changes` |

---

## 7. 输出格式

### 7.1 Text 输出示例

**示例 1：安全风险（FAIL）**

```bash
$ ai-diff-guard scan
```

```
ai-diff-guard scan result
═════════════════════════

Risk Score:  78/100    Status: FAIL (threshold: 70)
Files: 5    Additions: +89    Deletions: -12

Hits (4 rules matched):
──────────────────────

  [CRITICAL] SEC_PERMIT_ALL (25 pts)
    src/main/java/com/app/SecurityConfig.java:42
    │ .authorizeRequests().anyRequest().permitAll()
    → Action: security_review

  [CRITICAL] SEC_TLS_SKIP (25 pts)
    pkg/client/http.go:18
    │ InsecureSkipVerify: true
    → Action: security_review

  [HIGH] PATH_AUTH (15 pts)
    src/main/java/com/app/auth/UserService.java
    → Action: security_review

  [MEDIUM] SCALE_FILE_TOO_LARGE (10 pts)
    src/main/java/com/app/SecurityConfig.java (320 lines changed)
    → Action: split_changes

Suggested Actions:
  [ ] Run security review on flagged files
  [ ] Verify TLS settings are intentional
  [ ] Consider splitting large file changes
```

**示例 2：低风险（PASS）**

```bash
$ ai-diff-guard scan --threshold 80
```

```
ai-diff-guard scan result
═════════════════════════

Risk Score:  15/100    Status: PASS (threshold: 80)
Files: 3    Additions: +22    Deletions: -8

Hits (1 rule matched):
──────────────────────

  [MEDIUM] PATH_DB_MIGRATION (10 pts)
    db/migrations/20260311_add_index.sql
    → Action: backup_db, run_tests

  [LOW] PATH_BUILD (5 pts)
    go.mod
    → Action: check_deps

Suggested Actions:
  [ ] Back up database before applying migration
  [ ] Run test suite
  [ ] Review dependency changes
```

**示例 3：无风险（PASS）**

```bash
$ ai-diff-guard scan --range HEAD~1..HEAD
```

```
ai-diff-guard scan result
═════════════════════════

Risk Score:   0/100    Status: PASS (threshold: 70)
Files: 1    Additions: +3    Deletions: -1

No rules matched. All clear.
```

### 7.2 JSON 输出示例

```bash
$ ai-diff-guard scan --format json
```

```json
{
  "version": "0.1.0",
  "status": "fail",
  "risk_score": 78,
  "threshold": 70,
  "summary": {
    "files_changed": 5,
    "additions": 89,
    "deletions": 12
  },
  "hits": [
    {
      "rule_id": "SEC_PERMIT_ALL",
      "severity": "critical",
      "score": 25,
      "file": "src/main/java/com/app/SecurityConfig.java",
      "line": 42,
      "evidence": ".authorizeRequests().anyRequest().permitAll()",
      "actions": ["security_review"]
    },
    {
      "rule_id": "SEC_TLS_SKIP",
      "severity": "critical",
      "score": 25,
      "file": "pkg/client/http.go",
      "line": 18,
      "evidence": "InsecureSkipVerify: true",
      "actions": ["security_review"]
    },
    {
      "rule_id": "PATH_AUTH",
      "severity": "high",
      "score": 15,
      "file": "src/main/java/com/app/auth/UserService.java",
      "line": null,
      "evidence": "path matched: **/auth/**",
      "actions": ["security_review"]
    },
    {
      "rule_id": "SCALE_FILE_TOO_LARGE",
      "severity": "medium",
      "score": 10,
      "file": "src/main/java/com/app/SecurityConfig.java",
      "line": null,
      "evidence": "320 lines changed (threshold: 300)",
      "actions": ["split_changes"]
    }
  ],
  "actions": ["security_review", "split_changes"]
}
```

---

## 8. 配置文件

默认路径：项目根目录 `.ai-diff-guard.yaml`，不存在则使用全部内置默认值。

### Schema 示例

```yaml
# .ai-diff-guard.yaml
threshold: 70

# 全局忽略路径（这些文件不参与任何规则扫描）
ignore_paths:
  - "vendor/**"
  - "node_modules/**"
  - "**/*_test.go"
  - "**/*.min.js"

rules:
  # 禁用某条规则
  SEC_TODO_HACK:
    enabled: false

  # 调整分值
  SEC_EMPTY_CATCH:
    score: 15

  # 调整阈值（ScaleRule）
  SCALE_FILE_TOO_LARGE:
    params:
      max_lines: 500

  SCALE_TOO_MANY_FILES:
    params:
      max_files: 30

  # 缩小路径规则的匹配范围
  PATH_AUTH:
    extra_patterns:
      - "**/iam/**"
    ignore_patterns:
      - "**/auth/test/**"
```

**验收标准：**
- 配置文件不存在：静默使用默认值，不报错
- 配置文件 YAML 格式错误：输出解析错误信息 + 文件路径，exit 2
- 未知 rule_id：输出 warning 但不阻断扫描
- `enabled: false` 的规则不参与扫描和计分

---

## 9. Git Hook / CI 集成

### 9.1 Git pre-commit hook

```bash
$ ai-diff-guard install-hook
# 写入 .git/hooks/pre-commit：
```

hook 内容：

```bash
#!/bin/sh
ai-diff-guard scan --threshold 70
```

### 9.2 GitHub Actions（最小示例）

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
          curl -sL https://github.com/yourname/ai-diff-guard/releases/latest/download/ai-diff-guard-linux-amd64 -o /usr/local/bin/ai-diff-guard
          chmod +x /usr/local/bin/ai-diff-guard
      - name: Scan PR diff
        run: |
          ai-diff-guard scan --range origin/main..HEAD --threshold 70 --format json
```

---

## 10. 项目结构（建议）

```
ai-diff-guard/
├── cmd/
│   └── root.go           # cobra 根命令
│   └── scan.go            # scan 子命令
│   └── rules.go           # rules list 子命令
│   └── hook.go            # install-hook 子命令
│   └── version.go         # version 子命令
├── internal/
│   ├── diff/
│   │   └── parser.go      # diff 解析：文件 -> hunks -> lines
│   ├── engine/
│   │   ├── engine.go       # 规则引擎：加载规则、执行扫描、汇总分数
│   │   ├── path_rule.go    # PathRule 实现
│   │   ├── regex_rule.go   # RegexRule 实现
│   │   └── scale_rule.go   # ScaleRule 实现
│   ├── config/
│   │   └── config.go       # YAML 配置加载与合并
│   ├── output/
│   │   ├── text.go         # text 格式输出
│   │   └── json.go         # json 格式输出
│   └── rules/
│       └── defaults.go     # 15 条默认规则定义
├── main.go
├── go.mod
├── .ai-diff-guard.yaml     # 示例配置
└── README.md               # 极简：安装 + 3 个示例
```

---

## 11. 里程碑

### v0.1 — 核心可用

**Must-have：**

| # | 任务 | 预估 | 验收标准 |
|---|------|------|----------|
| T1 | 项目初始化：go mod、cobra 骨架、main.go、`version` 命令 | 1h | `ai-diff-guard version` 输出版本号 |
| T2 | diff 解析器：解析 `git diff` 统一输出为内部结构（file/hunks/lines） | 2h | 能正确解析包含新增、删除、修改、重命名的 diff |
| T3 | diff 获取：执行 `git diff --staged`，支持 `--range` 和 `--diff-file` | 1.5h | 三种输入源均能获取到 diff 内容 |
| T4 | 规则引擎骨架：Rule 接口 + Engine（加载规则、遍历 diff、收集 hits、计分） | 2h | 空规则集时 score=0，单条规则命中时 score 正确 |
| T5 | PathRule 实现 + 6 条默认 PathRule | 1.5h | glob 匹配正确，命中时生成 hit 包含文件路径 |
| T6 | RegexRule 实现 + 7 条默认 RegexRule | 2h | 只扫描 `+` 行，命中时生成 hit 包含文件名:行号+片段 |
| T7 | ScaleRule 实现 + 2 条默认 ScaleRule | 1h | 单文件行数/总文件数超阈值时命中 |
| T8 | Text 输出：按第 7.1 节格式输出 | 1.5h | 输出包含 score/status/hits/actions |
| T9 | `scan` 命令整合：参数解析 + 退出码 + `--threshold` | 1.5h | exit code 0/1/2 按规范返回 |
| T10 | `rules list` 命令 | 0.5h | 列出 15 条规则的 id/severity/score/description |
| T11 | 错误处理：git 不可用、diff 为空、参数非法 | 1h | 各异常场景 exit 2 + 友好错误信息 |
| T12 | 端到端测试（含下方 8 个验收用例） | 2h | 全部通过 |

**Nice-to-have（v0.1 有余力可做）：**
- `--format json` 输出
- Makefile / GoReleaser 配置

**总预估：~17.5h（按 5h/周 = 3.5 周）**

### v0.2 — 可配置 + Hook 集成

**Must-have：**

| # | 任务 | 预估 |
|---|------|------|
| T13 | 配置文件加载：YAML 解析、与默认规则合并（enable/disable/score/params） | 2h |
| T14 | `ignore_paths` 全局路径忽略 | 1h |
| T15 | `--format json` JSON 输出 | 1.5h |
| T16 | `--fail-on` 按等级失败策略 | 1h |
| T17 | `install-hook` 命令（pre-commit / pre-push / --uninstall） | 2h |
| T18 | 配置文件错误处理（格式错误、未知 rule_id warning） | 1h |
| T19 | 跨平台构建（GoReleaser，macOS/Linux/Windows） | 1.5h |
| T20 | v0.2 验收测试 | 2h |

**Nice-to-have：**
- `--config` 指定配置文件路径
- PathRule 的 `extra_patterns` / `ignore_patterns`
- CI 示例（GitHub Actions）

**总预估：~12h（按 5h/周 = 2.5 周）**

---

## 12. 验收用例

### v0.1 验收用例（8 个）

| # | 场景 | 输入 | 期望结果 |
|---|------|------|----------|
| AC1 | 高风险：权限放大 | staged diff 包含 `permitAll()` | score >= 25，status=FAIL（默认阈值 70 下若叠加其他命中），hit 包含 `SEC_PERMIT_ALL`，exit 1 |
| AC2 | 高风险：TLS 关闭 + 硬编码密钥 | staged diff 包含 `InsecureSkipVerify: true` 和 `password = "abcd1234"` | score >= 50，两条 critical hit，exit 1 |
| AC3 | 低风险：仅改 README | staged diff 只修改 `README.md` | score = 0，status=PASS，无 hit，exit 0 |
| AC4 | 中风险：DB 迁移 + 大文件 | staged diff 修改 `db/migrations/xxx.sql`（400 行） | 命中 `PATH_DB_MIGRATION` + `SCALE_FILE_TOO_LARGE`，score=20 |
| AC5 | 自定义阈值：低阈值触发失败 | staged diff score=15，`--threshold 10` | status=FAIL，exit 1 |
| AC6 | 空 diff | 无 staged changes，无 `--range`/`--diff-file` | 提示 "No staged changes found"，exit 0 |
| AC7 | 错误：git 不可用 | 在非 git 目录运行 | 输出错误信息，exit 2 |
| AC8 | 扫描 commit 区间 | `--range HEAD~2..HEAD`，区间含 auth/ 文件变更 | 正确扫描该区间，命中 `PATH_AUTH` |

### v0.2 追加验收用例

| # | 场景 | 期望结果 |
|---|------|----------|
| AC9 | 配置 disable 规则 | `SEC_TODO_HACK: enabled: false`，diff 含 TODO → 该规则不命中 |
| AC10 | 配置 ignore_paths | `ignore_paths: ["vendor/**"]`，vendor 下文件变更不触发任何规则 |
| AC11 | `--fail-on high` | diff 仅命中 medium 规则 → exit 0；命中 high 规则 → exit 1 |
| AC12 | JSON 输出结构正确 | 输出可被 `jq .status` 解析，字段齐全 |
| AC13 | install-hook + uninstall | 安装后 `.git/hooks/pre-commit` 存在且可执行；卸载后内容移除 |
| AC14 | 配置文件 YAML 格式错误 | 输出解析错误 + 文件路径，exit 2 |

---

## 13. 技术决策记录

| 决策 | 选择 | 理由 |
|------|------|------|
| 语言 | Go | 单二进制、跨平台、性能好 |
| CLI 框架 | cobra | Go 生态标准，自带 help/completion |
| diff 解析 | 自实现或 `sourcegraph/go-diff` | 统一 diff 格式解析，结构化为 file/hunk/line |
| 配置格式 | YAML | 开发者熟悉，结构清晰 |
| 正则引擎 | Go 标准库 `regexp` | 无需 PCRE，标准库够用 |
| 输出美化 | 纯 `fmt` + ANSI color | v0.1 不引入 UI 库，保持简单 |

---

## 14. 发布

- License: MIT
- 分发: GitHub Releases（macOS amd64/arm64, Linux amd64/arm64, Windows amd64）
- 安装:
  ```bash
  # macOS/Linux
  curl -sL https://github.com/yourname/ai-diff-guard/releases/latest/download/ai-diff-guard-$(uname -s)-$(uname -m) \
    -o /usr/local/bin/ai-diff-guard && chmod +x /usr/local/bin/ai-diff-guard
  ```
- 贡献: 主要通过新增/调整规则（在 `internal/rules/defaults.go` 中添加）
