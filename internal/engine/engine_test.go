package engine

import (
	"regexp"
	"strings"
	"testing"

	"github.com/jeck5001/ai-diff-guard/internal/diff"
)

func mustCompile(pattern string) *regexp.Regexp {
	return regexp.MustCompile(pattern)
}

func TestEngineScan(t *testing.T) {
	diffContent := `diff --git a/src/auth/login.go b/src/auth/login.go
index 1234567..abcdefg 100644
--- a/src/auth/login.go
+++ b/src/auth/login.go
@@ -10,3 +10,5 @@ func Login() {
     existing code
+    password = "hardcoded123456"
+    InsecureSkipVerify: true
`
	dr, err := diff.Parse(strings.NewReader(diffContent))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	rules := []Rule{
		&PathRule{
			RuleID:   "PATH_AUTH",
			Sev:      SeverityHigh,
			Score_:   15,
			Patterns: []string{"**/auth/**"},
			Enabled:  true,
		},
		&RegexRule{
			RuleID:  "SEC_TLS_SKIP",
			Sev:     SeverityCritical,
			Score_:  25,
			Pattern: mustCompile(`(?i)InsecureSkipVerify\s*[:=]\s*true`),
			Enabled: true,
		},
	}

	eng := New(rules)
	result := eng.Scan(dr, 70)

	if result.RiskScore != 40 {
		t.Errorf("expected score 40, got %d", result.RiskScore)
	}
	if result.Status != "pass" {
		t.Errorf("expected pass, got %s", result.Status)
	}
	if len(result.Hits) != 2 {
		t.Errorf("expected 2 hits, got %d", len(result.Hits))
	}
}

func TestEngineScoreClamp(t *testing.T) {
	diffContent := `diff --git a/src/auth/config.go b/src/auth/config.go
index 1234567..abcdefg 100644
--- a/src/auth/config.go
+++ b/src/auth/config.go
@@ -1,3 +1,6 @@
+permitAll()
+InsecureSkipVerify: true
+password = "supersecret123"
`
	dr, err := diff.Parse(strings.NewReader(diffContent))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	rules := []Rule{
		&RegexRule{RuleID: "R1", Sev: SeverityCritical, Score_: 40, Pattern: mustCompile(`permitAll`), Enabled: true},
		&RegexRule{RuleID: "R2", Sev: SeverityCritical, Score_: 40, Pattern: mustCompile(`InsecureSkipVerify`), Enabled: true},
		&RegexRule{RuleID: "R3", Sev: SeverityCritical, Score_: 40, Pattern: mustCompile(`password`), Enabled: true},
	}

	eng := New(rules)
	result := eng.Scan(dr, 70)

	if result.RiskScore != 100 {
		t.Errorf("expected clamped score 100, got %d", result.RiskScore)
	}
}

func TestDisabledRuleSkipped(t *testing.T) {
	diffContent := `diff --git a/test.go b/test.go
index 1234567..abcdefg 100644
--- a/test.go
+++ b/test.go
@@ -1,3 +1,4 @@
+// TODO: fix later
`
	dr, err := diff.Parse(strings.NewReader(diffContent))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	rules := []Rule{
		&RegexRule{RuleID: "TODO", Sev: SeverityLow, Score_: 3, Pattern: mustCompile(`TODO`), Enabled: false},
	}

	eng := New(rules)
	result := eng.Scan(dr, 70)

	if len(result.Hits) != 0 {
		t.Errorf("expected 0 hits for disabled rule, got %d", len(result.Hits))
	}
}

func TestHasSeverity(t *testing.T) {
	hits := []Hit{
		{Severity: SeverityMedium},
		{Severity: SeverityLow},
	}
	if !HasSeverity(hits, SeverityMedium) {
		t.Error("expected to find medium severity")
	}
	if HasSeverity(hits, SeverityCritical) {
		t.Error("did not expect to find critical severity")
	}
}
