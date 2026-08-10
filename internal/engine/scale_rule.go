package engine

import (
	"fmt"

	"github.com/jeck5001/ai-diff-guard/internal/diff"
)

type ScaleRule struct {
	RuleID      string
	Desc        string
	Sev         Severity
	Score_      int
	MaxLines    int // for per-file line threshold
	MaxFiles    int // for total file count threshold
	ActionsList []string
	Enabled     bool
}

func (r *ScaleRule) ID() string            { return r.RuleID }
func (r *ScaleRule) Description() string   { return r.Desc }
func (r *ScaleRule) GetSeverity() Severity { return r.Sev }
func (r *ScaleRule) GetScore() int         { return r.Score_ }
func (r *ScaleRule) GetActions() []string  { return r.ActionsList }
func (r *ScaleRule) SetScore(s int)        { r.Score_ = s }
func (r *ScaleRule) SetEnabled(e bool)     { r.Enabled = e }
func (r *ScaleRule) IsEnabled() bool       { return r.Enabled }

func (r *ScaleRule) Evaluate(result *diff.DiffResult) []Hit {
	var hits []Hit

	if r.MaxLines > 0 {
		for _, f := range result.Files {
			name := f.NewName
			if name == "" {
				name = f.OldName
			}
			changed := f.Additions + f.Deletions
			if changed > r.MaxLines {
				hits = append(hits, Hit{
					RuleID:   r.RuleID,
					Severity: r.Sev,
					Score:    r.Score_,
					File:     name,
					Line:     nil,
					Evidence: fmt.Sprintf("%d lines changed (threshold: %d)", changed, r.MaxLines),
					Actions:  r.ActionsList,
				})
			}
		}
	}

	if r.MaxFiles > 0 {
		if len(result.Files) > r.MaxFiles {
			hits = append(hits, Hit{
				RuleID:   r.RuleID,
				Severity: r.Sev,
				Score:    r.Score_,
				File:     "",
				Line:     nil,
				Evidence: fmt.Sprintf("%d files changed (threshold: %d)", len(result.Files), r.MaxFiles),
				Actions:  r.ActionsList,
			})
		}
	}

	return hits
}
