<p align="center">
  <h1 align="center">ai-diff-guard</h1>
  <p align="center">Local Git Diff Risk Scanner CLI | Offline | Zero External API | Single Binary</p>
  <p align="center">
    <a href="README.md">English</a>
    &nbsp;|&nbsp;
    <a href="README_zh.md">中文</a>
  </p>
</p>

---

> Scan `git diff` with rule-based analysis + risk scoring. Intercept high-risk changes before commit/push. No network, no AI model — install and use immediately.

## Table of Contents

- [Why?](#why)
- [Features](#features)
- [Quick Start](#quick-start)
- [Usage Examples](#usage-examples)
- [CLI Reference](#cli-reference)
- [Built-in Rules](#built-in-rules)
- [Configuration](#configuration)
- [Git Hook Integration](#git-hook-integration)
- [CI/CD Integration](#cicd-integration)
- [Exit Codes](#exit-codes)
- [Project Structure](#project-structure)
- [Building from Source](#building-from-source)
- [Contributing](#contributing)
- [License](#license)

---

## Why?

Most security incidents in codebases don't come from sophisticated attacks — they come from small, careless mistakes that slip through code review unnoticed.

### Accidentally committed a secret

```java
// Added for debugging, forgot to remove
String apiKey = "sk-proj-abc123xyz456...";
```

Once pushed to a public repo, bots scrape it within seconds. ai-diff-guard catches this **before** you commit.

### Disabled TLS verification "just for testing"

```go
// "Let me get it working first..."
InsecureSkipVerify: true
```

Fine in dev, but if this line hides in a large PR and reaches production, it opens a man-in-the-middle attack vector. Reviewers can't catch everything line-by-line.

### A PR that touches 50 files

The changeset grew out of control. The reviewer opens it, sees 50 files and 2000 lines, and rubber-stamps an approval. ai-diff-guard flags this: *"Too many files changed — consider splitting."*

### Someone modified auth or CI/CD config

Changes to `auth/`, `security/`, `Jenkinsfile`, or `Dockerfile` can have global impact, but in a plain diff they look the same as editing a README. ai-diff-guard automatically flags sensitive paths as high-risk.

### How it works

```
Write code → git add → git commit → ai-diff-guard scans automatically → blocks if high risk
                                          ↑
                                     This step is automatic
                                     once you install the hook
```

It runs **15 local rules** against your diff — no network, no AI model, no waiting:

| What it checks | How | Examples |
|----------------|-----|---------|
| Sensitive paths modified | File path glob | `auth/`, `crypto/`, `Dockerfile` |
| Dangerous code added | Regex on `+` lines | Hardcoded passwords, `permitAll()`, `eval()` |
| Change scale too large | Line/file count | Single file 300+ lines, 20+ files total |

### What it is NOT

It is **not** a SAST tool, not an AI code reviewer, and not a SonarQube replacement. Those do full-codebase static analysis. ai-diff-guard only looks at **what changed this time** — it's a lightweight guardrail before commit, like a highway barrier that catches you when you drift.

### Who is it for?

- **Solo developers** — install a pre-commit hook, prevent your own mistakes
- **Small teams** — no dedicated security team? This covers the basics
- **CI/CD pipelines** — auto-scan PRs, flag high-risk changes for reviewers

---

## Features

| Feature | Description |
|---------|-------------|
| Fully Offline | No external API calls. All logic runs locally |
| Single Binary | Compiled Go binary, zero runtime dependencies |
| 15 Built-in Rules | Path glob + content regex + change scale detection |
| Risk Scoring | 0–100 score with configurable threshold |
| Git Hook Ready | One command to install pre-commit / pre-push hook |
| CI/CD Friendly | JSON output + exit codes for pipeline integration |
| Configurable | YAML config to enable/disable rules and adjust scores |

---

## Quick Start

### Install

**From source:**

```bash
git clone https://github.com/jeck5001/ai-diff-guard.git
cd ai-diff-guard
go build -o ai-diff-guard .
sudo mv ai-diff-guard /usr/local/bin/
```

**Verify:**

```bash
ai-diff-guard version
# ai-diff-guard v0.1.0
```

### First Scan

```bash
# Scan staged changes (default)
ai-diff-guard scan

# Scan a commit range
ai-diff-guard scan --range HEAD~3..HEAD

# Scan a diff file
ai-diff-guard scan --diff-file changes.diff
```

### Install Git Hook

```bash
ai-diff-guard install-hook
```

From now on, every `git commit` will be automatically scanned.

---

## Usage Examples

### Example 1: High Risk — Security Issues (FAIL)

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

Detected hardcoded secrets, disabled TLS verification, and overly permissive access control. Commit blocked (exit 1).

### Example 2: Clean — All Clear (PASS)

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

### Example 3: JSON Output for CI/CD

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

## CLI Reference

### `ai-diff-guard scan`

Scan git diff for risk patterns.

```
ai-diff-guard scan [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| *(no flag)* | - | - | Scan `git diff --staged` |
| `--range` | string | - | Commit range, e.g. `HEAD~3..HEAD` |
| `--diff-file` | path | - | Path to a diff file |
| `--threshold` | int | `70` | Risk score threshold (0–100) |
| `--format` | enum | `text` | Output format: `text` / `json` |
| `--config` | path | `.ai-diff-guard.yaml` | Config file path |
| `--fail-on` | enum | - | Fail on severity: `critical` / `high` / `medium` / `low` |

**Input priority:** `--diff-file` > `--range` > `git diff --staged`

### `ai-diff-guard rules list`

List all built-in rules.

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

Install/uninstall git hook for automatic scanning.

```
ai-diff-guard install-hook [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--type` | enum | `pre-commit` | Hook type: `pre-commit` / `pre-push` |
| `--uninstall` | bool | `false` | Remove the hook |

```bash
# Install pre-commit hook
ai-diff-guard install-hook

# Install pre-push hook
ai-diff-guard install-hook --type pre-push

# Uninstall
ai-diff-guard install-hook --uninstall
```

### `ai-diff-guard version`

Print the version.

```bash
$ ai-diff-guard version
ai-diff-guard v0.1.0
```

---

## Built-in Rules

### Risk Scoring

```
total_score = sum(score of each matched rule hit)
final_score = min(total_score, 100)    // clamped to 100
```

- Same rule hitting multiple times in the same file: scores accumulate.
- Same rule hitting across different files: scores accumulate separately.

### Severity Levels

| Severity | Description |
|----------|-------------|
| `critical` | Almost certainly requires human review |
| `high` | Strongly recommended for review |
| `medium` | Worth attention |
| `low` | Informational |

### PathRule (6 rules)

Matches file paths using glob patterns.

| Rule ID | Severity | Score | Glob Patterns | Description |
|---------|----------|-------|---------------|-------------|
| `PATH_AUTH` | HIGH | 15 | `**/auth/**`, `**/security/**`, `**/acl/**` | Auth module modified |
| `PATH_CRYPTO` | HIGH | 15 | `**/crypto/**`, `**/cert/**`, `**/ssl/**`, `**/tls/**` | Crypto files modified |
| `PATH_DB_MIGRATION` | MEDIUM | 10 | `**/migration/**`, `**/migrations/**`, `**/db/**` | DB migration changed |
| `PATH_CI_CD` | MEDIUM | 10 | `.github/workflows/**`, `Jenkinsfile`, `.gitlab-ci.yml`, `.circleci/**` | CI/CD config modified |
| `PATH_DEPLOY` | MEDIUM | 10 | `Dockerfile`, `docker-compose*.yml`, `k8s/**`, `**/helm/**` | Deploy config modified |
| `PATH_BUILD` | LOW | 5 | `pom.xml`, `build.gradle*`, `package.json`, `go.mod`, `Cargo.toml`, `requirements*.txt` | Build config modified |

### RegexRule (7 rules)

Scans **added lines** (`+` lines in diff) with regex.

| Rule ID | Severity | Score | Pattern | Description |
|---------|----------|-------|---------|-------------|
| `SEC_PERMIT_ALL` | CRITICAL | 25 | `permitAll\|allowAll\|chmod 777` | Permission escalation |
| `SEC_TLS_SKIP` | CRITICAL | 25 | `InsecureSkipVerify: true` etc. | TLS verification disabled |
| `SEC_HARDCODED_SECRET` | CRITICAL | 25 | `password\|secret\|api_key = "..."` | Hardcoded secrets |
| `SEC_EMPTY_CATCH` | MEDIUM | 8 | `catch(...) {}` | Empty catch block |
| `SEC_EVAL` | HIGH | 15 | `eval()\|exec()` | Dynamic code execution |
| `SEC_TODO_HACK` | LOW | 3 | `TODO\|HACK\|FIXME\|XXX` | TODO/HACK markers |
| `SEC_LOG_SENSITIVE` | HIGH | 15 | `log(... token\|secret\|password)` | Sensitive info in logs |

### ScaleRule (2 rules)

Detects large-scale changes by line count and file count.

| Rule ID | Severity | Score | Threshold | Description |
|---------|----------|-------|-----------|-------------|
| `SCALE_FILE_TOO_LARGE` | MEDIUM | 10 | Single file > 300 lines changed | File change too large |
| `SCALE_TOO_MANY_FILES` | MEDIUM | 10 | Total files > 20 | Too many files changed |

---

## Configuration

Default path: `.ai-diff-guard.yaml` in the project root. If the file does not exist, all built-in defaults are used silently.

```yaml
# .ai-diff-guard.yaml

# Global risk score threshold (0-100)
threshold: 70

# Ignore paths (these files skip all rule scanning)
ignore_paths:
  - "vendor/**"
  - "node_modules/**"
  - "**/*_test.go"
  - "**/*.min.js"

# Rule overrides
rules:
  # Disable a rule
  SEC_TODO_HACK:
    enabled: false

  # Adjust score
  SEC_EMPTY_CATCH:
    score: 15

  # Adjust ScaleRule threshold
  SCALE_FILE_TOO_LARGE:
    params:
      max_lines: 500

  SCALE_TOO_MANY_FILES:
    params:
      max_files: 30
```

**Behavior:**

| Scenario | Behavior |
|----------|----------|
| Config file not found | Use defaults silently |
| YAML parse error | Print error + file path, exit 2 |
| Unknown `rule_id` | Print warning, continue scanning |
| `enabled: false` | Rule skipped from scanning and scoring |

---

## Git Hook Integration

### Install

```bash
# Pre-commit hook (default)
ai-diff-guard install-hook

# Pre-push hook
ai-diff-guard install-hook --type pre-push
```

The tool writes the following into `.git/hooks/pre-commit`:

```bash
#!/bin/sh

# >>> ai-diff-guard hook >>>
ai-diff-guard scan --threshold 70
# <<< ai-diff-guard hook <<<
```

- If a hook file already exists, content is **appended** (not overwritten).

### Uninstall

```bash
ai-diff-guard install-hook --uninstall
```

Only removes content between the `ai-diff-guard` markers. Other hooks are preserved.

---

## CI/CD Integration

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

### Parse JSON in CI

```bash
# Get risk score with jq
SCORE=$(ai-diff-guard scan --format json | jq '.risk_score')
echo "Risk score: $SCORE"

# Check status
STATUS=$(ai-diff-guard scan --format json | jq -r '.status')
if [ "$STATUS" = "fail" ]; then
  echo "Risk threshold exceeded!"
  exit 1
fi
```

---

## Exit Codes

| Code | Meaning | Trigger |
|------|---------|---------|
| `0` | **PASS** | Risk score <= threshold AND no `--fail-on` match |
| `1` | **FAIL** | Risk score > threshold OR `--fail-on` severity matched |
| `2` | **ERROR** | Git unavailable, diff parse failure, config error, invalid args |

---

## Project Structure

```
ai-diff-guard/
├── cmd/
│   ├── root.go              # Cobra root command
│   ├── scan.go              # scan subcommand
│   ├── rules.go             # rules list subcommand
│   ├── hook.go              # install-hook subcommand
│   └── version.go           # version subcommand
├── internal/
│   ├── diff/
│   │   ├── parser.go        # Unified diff parser
│   │   └── parser_test.go
│   ├── engine/
│   │   ├── engine.go        # Rule engine: load, scan, score
│   │   ├── engine_test.go
│   │   ├── path_rule.go     # PathRule implementation
│   │   ├── path_rule_test.go
│   │   ├── regex_rule.go    # RegexRule implementation
│   │   └── scale_rule.go    # ScaleRule implementation
│   ├── config/
│   │   └── config.go        # YAML config loader
│   ├── output/
│   │   ├── text.go          # Text output formatter
│   │   └── json.go          # JSON output formatter
│   └── rules/
│       └── defaults.go      # 15 default rule definitions
├── main.go                  # Entry point
├── go.mod
├── go.sum
└── .ai-diff-guard.yaml      # Example config
```

---

## Building from Source

**Prerequisites:** Go 1.21+ ([golang.org](https://golang.org/dl/))

```bash
# Clone
git clone https://github.com/jeck5001/ai-diff-guard.git
cd ai-diff-guard

# Build
go build -o ai-diff-guard .

# Run tests
go test ./...

# Cross-compile
GOOS=linux   GOARCH=amd64 go build -o ai-diff-guard-linux-amd64 .
GOOS=darwin  GOARCH=arm64 go build -o ai-diff-guard-darwin-arm64 .
GOOS=windows GOARCH=amd64 go build -o ai-diff-guard-windows-amd64.exe .
```

---

## Contributing

The easiest way to contribute is by adding or improving rules in [`internal/rules/defaults.go`](internal/rules/defaults.go).

**Adding a new rule:**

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

Three rule types are available:

| Type | Use When |
|------|----------|
| `PathRule` | Match by file path glob |
| `RegexRule` | Match added lines by regex |
| `ScaleRule` | Match by change size threshold |

---

## License

[MIT](LICENSE)
