package rules

import (
	"regexp"

	"github.com/jeck5001/ai-diff-guard/internal/engine"
)

func DefaultRules() []engine.Rule {
	return []engine.Rule{
		// === PathRule (6) ===
		&engine.PathRule{
			RuleID:      "PATH_AUTH",
			Desc:        "Authentication/authorization module modified",
			Sev:         engine.SeverityHigh,
			Score_:      15,
			Patterns:    []string{"**/auth/**", "**/security/**", "**/acl/**"},
			ActionsList: []string{"security_review"},
			Enabled:     true,
		},
		&engine.PathRule{
			RuleID:      "PATH_CRYPTO",
			Desc:        "Crypto/certificate files modified",
			Sev:         engine.SeverityHigh,
			Score_:      15,
			Patterns:    []string{"**/crypto/**", "**/cert/**", "**/ssl/**", "**/tls/**"},
			ActionsList: []string{"security_review"},
			Enabled:     true,
		},
		&engine.PathRule{
			RuleID:      "PATH_DB_MIGRATION",
			Desc:        "Database migration files changed",
			Sev:         engine.SeverityMedium,
			Score_:      10,
			Patterns:    []string{"**/migration/**", "**/migrations/**", "**/db/**"},
			ActionsList: []string{"backup_db", "run_tests"},
			Enabled:     true,
		},
		&engine.PathRule{
			RuleID:      "PATH_CI_CD",
			Desc:        "CI/CD configuration modified",
			Sev:         engine.SeverityMedium,
			Score_:      10,
			Patterns:    []string{".github/workflows/**", "Jenkinsfile", ".gitlab-ci.yml", ".circleci/**"},
			ActionsList: []string{"review_pipeline"},
			Enabled:     true,
		},
		&engine.PathRule{
			RuleID:      "PATH_DEPLOY",
			Desc:        "Deployment/container configuration modified",
			Sev:         engine.SeverityMedium,
			Score_:      10,
			Patterns:    []string{"Dockerfile", "docker-compose*.yml", "k8s/**", "**/helm/**"},
			ActionsList: []string{"review_config"},
			Enabled:     true,
		},
		&engine.PathRule{
			RuleID:      "PATH_BUILD",
			Desc:        "Build/dependency configuration modified",
			Sev:         engine.SeverityLow,
			Score_:      5,
			Patterns:    []string{"pom.xml", "build.gradle*", "package.json", "go.mod", "Cargo.toml", "requirements*.txt"},
			ActionsList: []string{"check_deps"},
			Enabled:     true,
		},

		// === RegexRule (7) ===
		&engine.RegexRule{
			RuleID:      "SEC_PERMIT_ALL",
			Desc:        "Permission escalation (permitAll/allow all)",
			Sev:         engine.SeverityCritical,
			Score_:      25,
			Pattern:     regexp.MustCompile(`(?i)(permitAll|allow\s*All|chmod\s+777)`),
			ActionsList: []string{"security_review"},
			Enabled:     true,
		},
		&engine.RegexRule{
			RuleID:      "SEC_TLS_SKIP",
			Desc:        "TLS/certificate verification disabled",
			Sev:         engine.SeverityCritical,
			Score_:      25,
			Pattern:     regexp.MustCompile(`(?i)(InsecureSkipVerify\s*[:=]\s*true|verify\s*[:=]\s*false|CURLOPT_SSL_VERIFYPEER\s*,\s*false|checkServerIdentity\s*:\s*\(\))`),
			ActionsList: []string{"security_review"},
			Enabled:     true,
		},
		&engine.RegexRule{
			RuleID:      "SEC_HARDCODED_SECRET",
			Desc:        "Suspected hardcoded secret/password",
			Sev:         engine.SeverityCritical,
			Score_:      25,
			Pattern:     regexp.MustCompile(`(?i)(password|passwd|secret|api_key|apikey|access_token|private_key)\s*[:=]\s*["'][^"']{8,}`),
			MaskValue:   true,
			ActionsList: []string{"check_secrets"},
			Enabled:     true,
		},
		&engine.RegexRule{
			RuleID:      "SEC_EMPTY_CATCH",
			Desc:        "Empty catch block (swallowed exception)",
			Sev:         engine.SeverityMedium,
			Score_:      8,
			Pattern:     regexp.MustCompile(`catch\s*\([^)]*\)\s*\{\s*\}`),
			ActionsList: []string{"add_error_handling"},
			Enabled:     true,
		},
		&engine.RegexRule{
			RuleID:      "SEC_EVAL",
			Desc:        "Dynamic code execution (eval/exec)",
			Sev:         engine.SeverityHigh,
			Score_:      15,
			Pattern:     regexp.MustCompile(`(?i)\b(eval|exec)\s*\(`),
			ActionsList: []string{"security_review"},
			Enabled:     true,
		},
		&engine.RegexRule{
			RuleID:      "SEC_TODO_HACK",
			Desc:        "TODO/HACK/FIXME marker left in code",
			Sev:         engine.SeverityLow,
			Score_:      3,
			Pattern:     regexp.MustCompile(`(?i)(TODO|HACK|FIXME|XXX)\b`),
			ActionsList: []string{"review_before_merge"},
			Enabled:     true,
		},
		&engine.RegexRule{
			RuleID:      "SEC_LOG_SENSITIVE",
			Desc:        "Sensitive info in log output",
			Sev:         engine.SeverityHigh,
			Score_:      15,
			Pattern:     regexp.MustCompile(`(?i)(log|print|console\.log|fmt\.Print|logger)\s*[.(]\s*.*\b(token|secret|password|credential)`),
			ActionsList: []string{"check_secrets"},
			Enabled:     true,
		},

		// === ScaleRule (2) ===
		&engine.ScaleRule{
			RuleID:      "SCALE_FILE_TOO_LARGE",
			Desc:        "Single file has too many changed lines",
			Sev:         engine.SeverityMedium,
			Score_:      10,
			MaxLines:    300,
			MaxFiles:    0,
			ActionsList: []string{"split_changes"},
			Enabled:     true,
		},
		&engine.ScaleRule{
			RuleID:      "SCALE_TOO_MANY_FILES",
			Desc:        "Too many files changed",
			Sev:         engine.SeverityMedium,
			Score_:      10,
			MaxLines:    0,
			MaxFiles:    20,
			ActionsList: []string{"split_changes"},
			Enabled:     true,
		},
	}
}
