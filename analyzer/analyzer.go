// Package analyzer adapts goconst to go/analysis.
package analyzer

import (
	"fmt"
	"go/token"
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
			fset, files := sourceFiles(pass)
			issues, err := goconst.Run(pass.Files, fset, pass.TypesInfo, &cfg)
			if err != nil {
				return nil, err
			}
			for _, issue := range issues {
				f := files[issue.Pos.Filename]
				if f == nil || issue.Pos.Offset < 0 || issue.Pos.Offset > f.Size() {
					return nil, fmt.Errorf("unexpected goconst position: %s", issue.Pos)
				}
				pos := f.Pos(issue.Pos.Offset)
				switch {
				case issue.DuplicateConst != "":
					pass.Reportf(pos, "constant with value %q duplicates %s", issue.Str, issue.DuplicateConst)
				case issue.MatchingConst != "":
					pass.Reportf(pos, "literal %q occurs %d times; use existing constant %s", issue.Str, issue.OccurrencesCount, issue.MatchingConst)
				default:
					pass.Reportf(pos, "literal %q occurs %d times; make it a constant", issue.Str, issue.OccurrencesCount)
				}
			}
			return nil, nil
		},
	}
}

// Run groups findings by filename and returns byte offsets. Keep distinct
// input files distinct even if //line maps them to the same name. Reuse the
// original token bases so the driver can resolve the reported positions.
func sourceFiles(pass *analysis.Pass) (*token.FileSet, map[string]*token.File) {
	files := make(map[string]*token.File, len(pass.Files))
	for _, file := range pass.Files {
		f := pass.Fset.File(file.Pos())
		files[f.Name()] = f
	}
	fset := token.NewFileSet()
	for _, f := range slices.SortedFunc(maps.Values(files), func(a, b *token.File) int { return a.Base() - b.Base() }) {
		fset.AddFile(f.Name(), f.Base(), f.Size()).SetLines(f.Lines())
	}
	return fset, files
}
