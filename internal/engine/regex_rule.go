package engine

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/jeck5001/ai-diff-guard/internal/diff"
)

type RegexRule struct {
	RuleID      string
	Desc        string
	Sev         Severity
	Score_      int
	Pattern     *regexp.Regexp
	MaskValue   bool // whether to mask matched values in evidence
	ActionsList []string
	Enabled     bool
}

func (r *RegexRule) ID() string            { return r.RuleID }
func (r *RegexRule) Description() string   { return r.Desc }
func (r *RegexRule) GetSeverity() Severity { return r.Sev }
func (r *RegexRule) GetScore() int         { return r.Score_ }
func (r *RegexRule) GetActions() []string  { return r.ActionsList }
func (r *RegexRule) SetScore(s int)        { r.Score_ = s }
func (r *RegexRule) SetEnabled(e bool)     { r.Enabled = e }
func (r *RegexRule) IsEnabled() bool       { return r.Enabled }

func (r *RegexRule) Evaluate(result *diff.DiffResult) []Hit {
	var hits []Hit
	for _, f := range result.Files {
		name := f.NewName
		if name == "" {
			name = f.OldName
		}
		for _, hunk := range f.Hunks {
			for _, line := range hunk.Lines {
				if line.Type != diff.LineAdd {
					continue
				}
				if r.Pattern.MatchString(line.Content) {
					evidence := r.buildEvidence(line.Content)
					lineNo := line.NewNo
					hits = append(hits, Hit{
						RuleID:   r.RuleID,
						Severity: r.Sev,
						Score:    r.Score_,
						File:     name,
						Line:     &lineNo,
						Evidence: evidence,
						Actions:  r.ActionsList,
					})
				}
			}
		}
	}
	return hits
}

func (r *RegexRule) buildEvidence(content string) string {
	match := r.Pattern.FindString(content)
	if match == "" {
		return strings.TrimSpace(content)
	}
	if r.MaskValue {
		return maskSecret(strings.TrimSpace(content))
	}
	return strings.TrimSpace(content)
}

func maskSecret(s string) string {
	// find the value part after = or : and mask it
	for _, sep := range []string{"=", ":"} {
		idx := strings.Index(s, sep)
		if idx == -1 {
			continue
		}
		value := strings.TrimSpace(s[idx+1:])
		value = strings.Trim(value, `"'`)
		if len(value) > 4 {
			masked := value[:2] + strings.Repeat("*", len(value)-4) + value[len(value)-2:]
			return fmt.Sprintf("%s%s%s", s[:idx+1], " ", masked)
		}
	}
	return s
}
