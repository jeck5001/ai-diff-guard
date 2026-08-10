package engine

import (
	"path/filepath"
	"strings"

	"github.com/jeck5001/ai-diff-guard/internal/diff"
)

type PathRule struct {
	RuleID      string
	Desc        string
	Sev         Severity
	Score_      int
	Patterns    []string
	ActionsList []string
	Enabled     bool
}

func (r *PathRule) ID() string          { return r.RuleID }
func (r *PathRule) Description() string { return r.Desc }
func (r *PathRule) GetSeverity() Severity { return r.Sev }
func (r *PathRule) GetScore() int       { return r.Score_ }
func (r *PathRule) GetActions() []string { return r.ActionsList }
func (r *PathRule) SetScore(s int)      { r.Score_ = s }
func (r *PathRule) SetEnabled(e bool)   { r.Enabled = e }
func (r *PathRule) IsEnabled() bool     { return r.Enabled }

func (r *PathRule) Evaluate(result *diff.DiffResult) []Hit {
	var hits []Hit
	for _, f := range result.Files {
		name := f.NewName
		if name == "" {
			name = f.OldName
		}
		if r.matchPath(name) {
			hits = append(hits, Hit{
				RuleID:   r.RuleID,
				Severity: r.Sev,
				Score:    r.Score_,
				File:     name,
				Line:     nil,
				Evidence: "path matched: " + r.matchedPattern(name),
				Actions:  r.ActionsList,
			})
		}
	}
	return hits
}

func (r *PathRule) matchPath(path string) bool {
	for _, pattern := range r.Patterns {
		if globMatch(pattern, path) {
			return true
		}
	}
	return false
}

func (r *PathRule) matchedPattern(path string) string {
	for _, pattern := range r.Patterns {
		if globMatch(pattern, path) {
			return pattern
		}
	}
	return ""
}

// globMatch matches a path against a pattern supporting ** (any depth).
// Pattern segments are split by "/" and matched recursively.
func globMatch(pattern, path string) bool {
	patParts := splitSlash(pattern)
	pathParts := splitSlash(filepath.ToSlash(path))
	return matchParts(patParts, pathParts)
}

func matchParts(pattern, path []string) bool {
	for len(pattern) > 0 {
		seg := pattern[0]

		if seg == "**" {
			pattern = pattern[1:]
			// ** at end matches everything remaining
			if len(pattern) == 0 {
				return true
			}
			// try matching rest of pattern at every position in path
			for i := 0; i <= len(path); i++ {
				if matchParts(pattern, path[i:]) {
					return true
				}
			}
			return false
		}

		if len(path) == 0 {
			return false
		}

		matched, _ := filepath.Match(seg, path[0])
		if !matched {
			return false
		}

		pattern = pattern[1:]
		path = path[1:]
	}

	return len(path) == 0
}

func splitSlash(s string) []string {
	var parts []string
	for _, p := range strings.Split(s, "/") {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return parts
}
