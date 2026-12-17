package sorter

import (
	"bytes"
	"strings"
	"testing"
)

func TestSort_PreservesHeaderBeforePackage(t *testing.T) {
	src := []byte("// license header\n// second line\n\npackage p\n\nconst B = 2\nconst A = 1\n")

	out, err := Sort(src)
	if err != nil {
		t.Fatalf("Sort: %v", err)
	}

	if !bytes.HasPrefix(out, []byte("// license header\n// second line\n\npackage p\n")) {
		t.Fatalf("expected header+package prefix preserved, got:\n%s", out)
	}
}

func TestSort_AnchorsStayAtOriginalIndices(t *testing.T) {
	src := []byte(strings.Join([]string{
		"package p",
		"",
		"const B = 2",
		"",
		"func init() {}",
		"",
		"const A = 1",
		"",
	}, "\n"))

	out, err := Sort(src)
	if err != nil {
		t.Fatalf("Sort: %v", err)
	}

	idxA := strings.Index(string(out), "const A")
	idxInit := strings.Index(string(out), "func init")
	idxB := strings.Index(string(out), "const B")
	if idxA == -1 || idxInit == -1 || idxB == -1 {
		t.Fatalf("missing expected decls in output:\n%s", out)
	}
	if !(idxA < idxInit && idxInit < idxB) {
		t.Fatalf("expected const A < init < const B; got indexes A=%d init=%d B=%d\n%s", idxA, idxInit, idxB, out)
	}
}

func TestSort_InsertsBlankLineBetweenFunctionBlocks(t *testing.T) {
	src := []byte(strings.Join([]string{
		"package p",
		"",
		"func b() {",
		"}",
		"func a() {",
		"}",
		"",
	}, "\n"))

	out, err := Sort(src)
	if err != nil {
		t.Fatalf("Sort: %v", err)
	}

	text := string(out)
	if !strings.Contains(text, "func a() {\n}\n\nfunc b() {") {
		t.Fatalf("expected blank line between function blocks, got:\n%s", out)
	}
}

func TestSort_InsertsBlankLineBetweenTypeDecls(t *testing.T) {
	src := []byte(strings.Join([]string{
		"package p",
		"",
		"type B struct{}",
		"type A struct{}",
		"",
	}, "\n"))

	out, err := Sort(src)
	if err != nil {
		t.Fatalf("Sort: %v", err)
	}

	text := string(out)
	if !strings.Contains(text, "type A struct{}\n\ntype B struct{}") {
		t.Fatalf("expected blank line between type declarations, got:\n%s", out)
	}
}
