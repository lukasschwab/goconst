package analyzer_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/jgautheron/goconst"
	"github.com/jgautheron/goconst/analyzer"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	t.Parallel()
	dir, clean, err := analysistest.WriteFiles(map[string]string{"p/p.go": `package p
const A = "existing"
const B = "existing" // want "duplicates A"
func f() string { return "existing" } // want "use existing constant A"
func g() string { return "existing" }
func h() string { return "another" } // want "make it a constant"
func i() string { return "another" }
`})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(clean)
	a := analyzer.New(goconst.Config{MinOccurrences: 2, MinStringLength: 3, MatchWithConstants: true, FindDuplicates: true})
	analysistest.Run(t, dir, a, "p")
}

func TestLineDirectives(t *testing.T) {
	t.Parallel()
	pass := &analysis.Pass{Fset: token.NewFileSet()}
	want := map[token.Pos]bool{}
	for _, name := range []string{"a.go", "b.go"} {
		f, err := parser.ParseFile(pass.Fset, name, "package p\n//line source.go:50\nfunc _() string { return \"same\" }\n", 0)
		if err != nil {
			t.Fatal(err)
		}
		pass.Files = append(pass.Files, f)
		want[f.Decls[0].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt).Results[0].Pos()] = true
	}
	pass.Report = func(d analysis.Diagnostic) {
		if !want[d.Pos] {
			t.Errorf("unexpected diagnostic at %v", d.Pos)
		}
		delete(want, d.Pos)
	}
	pass.Analyzer = analyzer.New(goconst.Config{MinOccurrences: 2, MinStringLength: 3})
	if _, err := pass.Analyzer.Run(pass); err != nil {
		t.Fatal(err)
	}
	if len(want) != 0 {
		t.Errorf("missing diagnostics at %v", want)
	}
}

func BenchmarkAnalyzer(b *testing.B) {
	pass := &analysis.Pass{Fset: token.NewFileSet(), Report: func(analysis.Diagnostic) {}}
	f, err := parser.ParseFile(pass.Fset, "../testdata/sample.go", nil, 0)
	if err != nil {
		b.Fatal(err)
	}
	pass.Files = []*ast.File{f}
	cfg := goconst.Config{MinStringLength: 3, MinOccurrences: 2, MatchWithConstants: true}
	pass.Analyzer = analyzer.New(cfg)
	b.Run("Run", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if _, err := goconst.Run(pass.Files, pass.Fset, pass.TypesInfo, &cfg); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Analyzer", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if _, err := pass.Analyzer.Run(pass); err != nil {
				b.Fatal(err)
			}
		}
	})
}
