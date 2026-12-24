package engine

// Import-scanning purity guard (plan #32 step 1): every .go file under
// engine/ (this tree, recursively) must not import the I/O package roots
// banned by the determinism contract (engine/determinism.go): os, net, io,
// log — exact or as a path prefix (net/http, io/fs, ...). fmt is allowed for
// errors only. Stdlib go/parser only — no new deps. The guard scans test
// files too, including this one: they must stay clean as well.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// bannedRoots are the banned import path roots (see package comment).
var bannedRoots = map[string]bool{"os": true, "net": true, "io": true, "log": true}

// bannedImportsIn returns one message per banned import found in f.
func bannedImportsIn(f *ast.File) []string {
	var bad []string
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue // unparseable import literal: not our business here
		}
		root, _, _ := strings.Cut(p, "/")
		if bannedRoots[root] {
			bad = append(bad, "banned import "+p+" (root "+root+")")
		}
	}
	return bad
}

// scanImports parses src as the Go file named filename and returns banned
// imports. A parse error is reported as a violation (fail closed: an
// unscannable file cannot be proven pure).
func scanImports(filename string, src []byte) []string {
	f, err := parser.ParseFile(token.NewFileSet(), filename, src, parser.ImportsOnly)
	if err != nil {
		return []string{"parse error: " + err.Error()}
	}
	return bannedImportsIn(f)
}

// collectGoFiles returns every .go file under dir, recursively. filepath.Glob
// matches non-hidden entries only (hidden dirs are skipped); recursing into a
// non-directory entry yields nothing, so no os.Stat is needed — this test
// file must itself stay free of banned imports.
func collectGoFiles(dir string) []string {
	entries, err := filepath.Glob(filepath.Join(dir, "*"))
	if err != nil {
		return nil // ErrBadPattern only — impossible for our patterns
	}
	var out []string
	for _, e := range entries {
		if strings.HasSuffix(e, ".go") {
			out = append(out, e)
		} else {
			out = append(out, collectGoFiles(e)...)
		}
	}
	return out
}

// TestEngineTreeHasNoBannedImports walks every .go file under engine/ (the
// test working directory) and fails on any banned import.
func TestEngineTreeHasNoBannedImports(t *testing.T) {
	files := collectGoFiles(".")
	if len(files) == 0 {
		t.Fatal("purity guard collected no Go files under engine/ — the scan is broken")
	}
	var bad []string
	for _, name := range files {
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		if err != nil {
			bad = append(bad, name+": parse error: "+err.Error())
			continue
		}
		for _, msg := range bannedImportsIn(f) {
			bad = append(bad, name+": "+msg)
		}
	}
	if len(bad) > 0 {
		t.Fatalf("engine/ purity violated (%d file(s)):\n%s", len(bad), strings.Join(bad, "\n"))
	}
}

// TestScanImportsCatchesBannedRoots proves the scanner itself detects
// violations: every banned root (exact and prefixed) is caught, allowed
// packages are not.
func TestScanImportsCatchesBannedRoots(t *testing.T) {
	src := []byte(`package x

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/user"
	"path/filepath"
)
`)
	got := scanImports("bad.go", src)
	if len(got) != 7 {
		t.Fatalf("scanImports found %d violations, want 7 (io, io/fs, log, net, net/http, os, os/user): %v", len(got), got)
	}
}

// TestScanImportsAcceptsCleanFile proves the scanner does not false-positive.
func TestScanImportsAcceptsCleanFile(t *testing.T) {
	src := []byte(`package x

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/s1rlon/grand/engine/construction"
)
`)
	if got := scanImports("clean.go", src); len(got) != 0 {
		t.Fatalf("scanImports flagged a clean file: %v", got)
	}
}

// TestScanImportsFailsClosedOnParseError proves an unscannable file is
// reported, not skipped.
func TestScanImportsFailsClosedOnParseError(t *testing.T) {
	if got := scanImports("broken.go", []byte("this is not go")); len(got) != 1 {
		t.Fatalf("scanImports on unparseable source: got %v, want 1 parse-error violation", got)
	}
}
