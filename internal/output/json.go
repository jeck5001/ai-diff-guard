package output

import (
	"encoding/json"
	"io"

	"github.com/jeck5001/ai-diff-guard/internal/engine"
)

type JSONOutput struct {
	Version   string       `json:"version"`
	Status    string       `json:"status"`
	RiskScore int          `json:"risk_score"`
	Threshold int          `json:"threshold"`
	Summary   JSONSummary  `json:"summary"`
	Hits      []JSONHit    `json:"hits"`
	Actions   []string     `json:"actions"`
}

type JSONSummary struct {
	FilesChanged int `json:"files_changed"`
	Additions    int `json:"additions"`
	Deletions    int `json:"deletions"`
}

type JSONHit struct {
	RuleID   string   `json:"rule_id"`
	Severity string   `json:"severity"`
	Score    int      `json:"score"`
	File     string   `json:"file"`
	Line     *int     `json:"line"`
	Evidence string   `json:"evidence"`
	Actions  []string `json:"actions"`
}

func RenderJSON(w io.Writer, result *engine.ScanResult) error {
	out := JSONOutput{
		Version:   result.Version,
		Status:    result.Status,
		RiskScore: result.RiskScore,
		Threshold: result.Threshold,
		Summary: JSONSummary{
			FilesChanged: result.FilesChanged,
			Additions:    result.Additions,
			Deletions:    result.Deletions,
		},
		Actions: result.Actions,
	}

	if out.Actions == nil {
		out.Actions = []string{}
	}

	out.Hits = make([]JSONHit, 0, len(result.Hits))
	for _, h := range result.Hits {
		out.Hits = append(out.Hits, JSONHit{
			RuleID:   h.RuleID,
			Severity: string(h.Severity),
			Score:    h.Score,
			File:     h.File,
			Line:     h.Line,
			Evidence: h.Evidence,
			Actions:  h.Actions,
		})
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(out)
}
