package scanner

import (
	"regexp"
)

type Detector struct {
	patterns map[string]*regexp.Regexp
}

func NewDetector() *Detector {
	return &Detector{
		patterns: map[string]*regexp.Regexp{
			"aws_access_key": regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
			"github_token":   regexp.MustCompile(`ghp_[A-Za-z0-9]{36}`),
			"stripe_live":    regexp.MustCompile(`sk_live_[A-Za-z0-9]{24}`),
			"generic_secret": regexp.MustCompile(`(?i)(password|secret|token)[=:][^\s]+`),
		},
	}
}

func (d *Detector) Detect(line string) []string {
	var matches []string
	for name, regex := range d.patterns {
		if regex.MatchString(line) {
			matches = append(matches, name)
		}
	}
	return matches
}
