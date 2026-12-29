package structural

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/archtest"
)

var (
	// trade matches programs of the game that are sold. Free ones may be named where a document tells of them.
	trade = regexp.MustCompile(`(?i)\bsnowie\b|extreme[\s._-]?gammon|\bjellyfish\b|\bbgblitz\b|backgammon[\s._-]galaxy`)
	// other matches any other program by name, which no text of the app has.
	other = regexp.MustCompile(`(?i)\bgnu backgammon\b|\bgnubg\b|\bwildbg\b`)
	// told are the kinds of file whose words are read.
	told = []string{"", ".go", ".md", ".json", ".html", ".css", ".txt", ".svg", ".xml", ".ps1", ".sh", ".py", ".mod"}
)

// walked reads every file of a tree that is no part of its history or of a build.
func walked(root fs.FS, wanted func(path string) bool, each func(path string, body []byte) error) error {
	return fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "build" {
				return fs.SkipDir
			}
			return nil
		}
		if !wanted(path) {
			return nil
		}
		body, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		return each(path, body)
	})
}

// traded are the files that name a program that is sold.
func traded(root fs.FS) (out []string, err error) {
	err = walked(root, func(path string) bool { return slices.Contains(told, filepath.Ext(path)) }, func(path string, body []byte) error {
		if trade.MatchString(path) || trade.Match(body) {
			out = append(out, path)
		}
		return nil
	})
	return out, err
}

func built(path string) bool {
	return strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go")
}

// parsed gives each Go file that is built.
func parsed(root fs.FS, each func(path string, f *ast.File)) error {
	return walked(root, built, func(path string, body []byte) error {
		f, err := parser.ParseFile(token.NewFileSet(), path, body, 0)
		if err == nil {
			each(path, f)
		}
		return err
	})
}

// naming are the texts of the app that name another program.
func naming(root fs.FS) (out []string, err error) {
	err = parsed(root, func(path string, f *ast.File) {
		ast.Inspect(f, func(n ast.Node) bool {
			if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING && other.MatchString(l.Value) {
				out = append(out, path+": "+l.Value)
			}
			return true
		})
	})
	return out, err
}

// Where chance may come from: the dice of a match from the one command that is the app, by the system's own source;
// those of the games played for a measurement or for training from two packages the app is not built from.
const theApp = "cmd/inkgammon/"

var apart = []string{"internal/application/training/", "internal/application/versus/"}

// chances are the files that have a source of chance and should not, else are built into the app and should not be.
func chances(root fs.FS) (out []string, err error) {
	err = parsed(root, func(path string, f *ast.File) {
		in := func(dir string) bool { return strings.HasPrefix(path, dir) }
		for _, i := range f.Imports {
			of, _ := strconv.Unquote(i.Path.Value)
			switch {
			case of == "crypto/rand" && !in(theApp),
				strings.HasPrefix(of, "math/rand") && !in(theApp) && !slices.ContainsFunc(apart, in):
				out = append(out, path+" imports "+of)
			case !in("cmd/") && !slices.ContainsFunc(apart, in) || in(theApp):
				if slices.ContainsFunc(apart, func(p string) bool { return of+"/" == module+p }) {
					out = append(out, path+" is built with "+of)
				}
			}
		}
	})
	return out, err
}

func clean(t *testing.T, root string, of func(fs.FS) ([]string, error)) {
	t.Helper()
	found, err := of(os.DirFS(root))
	if err != nil || len(found) != 0 {
		t.Errorf("found %q, %v", found, err)
	}
}

func top() string { return filepath.Join("..", "..") }

// NFR-LEGAL.
func TestNoTradeName(t *testing.T) {
	t.Parallel()
	clean(t, top(), traded)
	clean(t, top(), naming)
}

// FR-032 and FR-069: dice come from the system's own source alone; neither the rules nor what the computer decides
// with has any.
func TestOneSourceOfDice(t *testing.T) {
	t.Parallel()
	clean(t, top(), chances)
}

// NFR-NET-001.
func TestNoNetwork(t *testing.T) {
	t.Parallel()
	archtest.Offline(t, top(), "./cmd/inkgammon")
}

// Each guard finds what is planted for it.
func TestTheGuardsBite(t *testing.T) {
	t.Parallel()
	sold := "Extreme" + " Gammon"
	source := func(of string) string { return "package a\n\nimport _ \"" + of + "\"\n" }
	for name, c := range map[string]struct {
		of   func(fs.FS) ([]string, error)
		path string
		text string
		want int
	}{
		"a trade name":                 {traded, "README.md", "Like " + sold + ".", 1},
		"a program in a text":          {naming, "a.go", "package a\n\nconst s = \"as good as gnubg\"\n", 1},
		"the same in a comment":        {naming, "a.go", "// gnubg\npackage a\n", 0},
		"chance in the rules":          {chances, "internal/domain/match/a.go", source("math/rand/v2"), 1},
		"chance in the application":    {chances, "internal/application/a.go", source("crypto/rand"), 1},
		"chance in the app":            {chances, theApp + "main.go", source("crypto/rand"), 0},
		"training in the app":          {chances, theApp + "main.go", source(module + "internal/application/training"), 1},
		"training behind the pages":    {chances, "internal/ui/paint/a.go", source(module + "internal/application/versus"), 1},
		"training in its own command":  {chances, "cmd/train/main.go", source(module + "internal/application/training"), 0},
		"chance of a measurement":      {chances, apart[1] + "a.go", source("math/rand/v2"), 0},
		"the system's for a measuring": {chances, apart[1] + "a.go", source("crypto/rand"), 1},
	} {
		dir := t.TempDir()
		at := filepath.Join(dir, filepath.FromSlash(c.path))
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte(c.text), 0o644); err != nil {
			t.Fatal(err)
		}
		if found, err := c.of(os.DirFS(dir)); err != nil || len(found) != c.want {
			t.Errorf("%s: %q, %v", name, found, err)
		}
	}
}
