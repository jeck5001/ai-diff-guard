package engine

import (
	"github.com/jeck5001/ai-diff-guard/internal/diff"
)

type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
)

type Hit struct {
	RuleID   string   `json:"rule_id"`
	Severity Severity `json:"severity"`
	Score    int      `json:"score"`
	File     string   `json:"file"`
	Line     *int     `json:"line"`
	Evidence string   `json:"evidence"`
	Actions  []string `json:"actions"`
}

type Rule interface {
	ID() string
	Description() string
	GetSeverity() Severity
	GetScore() int
	GetActions() []string
	Evaluate(result *diff.DiffResult) []Hit
	SetScore(score int)
	SetEnabled(enabled bool)
	IsEnabled() bool
}

type ScanResult struct {
	Version      string `json:"version"`
	Status       string `json:"status"`
	RiskScore    int    `json:"risk_score"`
	Threshold    int    `json:"threshold"`
	FilesChanged int    `json:"files_changed"`
	Additions    int    `json:"additions"`
	Deletions    int    `json:"deletions"`
	Hits         []Hit  `json:"hits"`
	Actions      []string `json:"actions"`
}

type Engine struct {
	rules []Rule
}

func New(rules []Rule) *Engine {
	return &Engine{rules: rules}
}

func (e *Engine) Scan(dr *diff.DiffResult, threshold int) *ScanResult {
	var hits []Hit
	actionsSet := make(map[string]bool)

	for _, rule := range e.rules {
		if !rule.IsEnabled() {
			continue
		}
		ruleHits := rule.Evaluate(dr)
		hits = append(hits, ruleHits...)
		for _, h := range ruleHits {
			for _, a := range h.Actions {
				actionsSet[a] = true
			}
		}
	}

	totalScore := 0
	for _, h := range hits {
		totalScore += h.Score
	}
	if totalScore > 100 {
		totalScore = 100
	}

	status := "pass"
	if totalScore > threshold {
		status = "fail"
	}

	var actions []string
	for a := range actionsSet {
		actions = append(actions, a)
	}

	return &ScanResult{
		Version:      "0.1.0",
		Status:       status,
		RiskScore:    totalScore,
		Threshold:    threshold,
		FilesChanged: len(dr.Files),
		Additions:    dr.TotalAdd,
		Deletions:    dr.TotalDel,
		Hits:         hits,
		Actions:      actions,
	}
}

func (e *Engine) Rules() []Rule {
	return e.rules
}

func HasSeverity(hits []Hit, sev Severity) bool {
	for _, h := range hits {
		if h.Severity == sev {
			return true
		}
	}
	return false
}
