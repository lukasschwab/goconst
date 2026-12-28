// Package analyzer adapts goconst to go/analysis.
package analyzer

import (
	"maps"
	"slices"

	"github.com/jgautheron/goconst"
	"golang.org/x/tools/go/analysis"
)

// New returns a goconst analyzer with a snapshot of cfg. The settings have
// the same semantics as goconst.Run, not the command's flag defaults.
func New(cfg goconst.Config) *analysis.Analyzer {
	cfg.IgnoreStrings = slices.Clone(cfg.IgnoreStrings)
	cfg.IgnoreFunctions = slices.Clone(cfg.IgnoreFunctions)
	cfg.ExcludeTypes = maps.Clone(cfg.ExcludeTypes)
	return &analysis.Analyzer{
		Name: "goconst",
		Doc:  "find repeated literals that could be replaced by constants",
		Run: func(pass *analysis.Pass) (any, error) {
			goconst.Analyze(pass.Files, pass.Fset, pass.TypesInfo, &cfg, func(issue goconst.Finding) {
				switch {
				case issue.DuplicateConst != "":
					pass.Reportf(issue.Pos, "constant with value %q duplicates %s", issue.Str, issue.DuplicateConst)
				case issue.MatchingConst != "":
					pass.Reportf(issue.Pos, "literal %q occurs %d times; use existing constant %s", issue.Str, issue.OccurrencesCount, issue.MatchingConst)
				default:
					pass.Reportf(issue.Pos, "literal %q occurs %d times; make it a constant", issue.Str, issue.OccurrencesCount)
				}
			})
			return nil, nil
		},
	}
}
