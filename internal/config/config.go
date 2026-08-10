package config

import (
	"fmt"
	"os"

	"github.com/jeck5001/ai-diff-guard/internal/engine"
	"gopkg.in/yaml.v3"
)

type RuleOverride struct {
	Enabled       *bool             `yaml:"enabled"`
	Score         *int              `yaml:"score"`
	Params        map[string]int    `yaml:"params"`
	ExtraPatterns []string          `yaml:"extra_patterns"`
	IgnorePatterns []string         `yaml:"ignore_patterns"`
}

type Config struct {
	Threshold   *int                       `yaml:"threshold"`
	IgnorePaths []string                   `yaml:"ignore_paths"`
	Rules       map[string]*RuleOverride   `yaml:"rules"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return nil, fmt.Errorf("reading config file %s: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config file %s: %w", path, err)
	}

	return &cfg, nil
}

func (c *Config) ApplyToRules(rules []engine.Rule) []string {
	var warnings []string

	if c.Rules == nil {
		return warnings
	}

	ruleMap := make(map[string]engine.Rule)
	for _, r := range rules {
		ruleMap[r.ID()] = r
	}

	for id, override := range c.Rules {
		rule, ok := ruleMap[id]
		if !ok {
			warnings = append(warnings, fmt.Sprintf("unknown rule_id in config: %s", id))
			continue
		}

		if override.Enabled != nil {
			rule.SetEnabled(*override.Enabled)
		}
		if override.Score != nil {
			rule.SetScore(*override.Score)
		}

		if sr, ok := rule.(*engine.ScaleRule); ok && override.Params != nil {
			if v, exists := override.Params["max_lines"]; exists {
				sr.MaxLines = v
			}
			if v, exists := override.Params["max_files"]; exists {
				sr.MaxFiles = v
			}
		}
	}

	return warnings
}
