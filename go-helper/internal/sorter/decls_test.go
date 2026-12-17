package sorter

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestClassifyTopLevelDecls_BasicCategoriesAndKeys(t *testing.T) {
	src := `package p

import "fmt"

const C = 1

var x int

type T struct{}

func NewT() T { return T{} }

func (t *T) Pub() {}

func (t T) priv() {}

func Helper() {}
`

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "in.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	infos := ClassifyTopLevelDecls(f)
	if len(infos) != len(f.Decls) {
		t.Fatalf("expected %d decl infos, got %d", len(f.Decls), len(infos))
	}

	assertHasDecl(t, infos, DeclCategoryImport, "fmt", "", false)
	assertHasDecl(t, infos, DeclCategoryConst, "C", "", false)
	assertHasDecl(t, infos, DeclCategoryVar, "x", "", false)
	assertHasDecl(t, infos, DeclCategoryType, "T", "", false)
	assertHasDecl(t, infos, DeclCategoryConstructor, "NewT", "", false)
	assertHasDecl(t, infos, DeclCategoryMethodPublic, "Pub", "T", false)
	assertHasDecl(t, infos, DeclCategoryMethodPrivate, "priv", "T", false)
	assertHasDecl(t, infos, DeclCategoryHelper, "Helper", "", false)
}

func TestClassifyTopLevelDecls_Anchors(t *testing.T) {
	src := `package p

/* cgo preamble */
import "C"

//go:generate echo hi
func AnchoredByGoDirective() {}

func init() {}

var anchoredInit = 1

var (
	//go:embed file.txt
	embedded string
)

var movable int
`

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "in.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	infos := ClassifyTopLevelDecls(f)

	assertHasDecl(t, infos, DeclCategoryImport, "C", "", true)
	assertHasDecl(t, infos, DeclCategoryHelper, "AnchoredByGoDirective", "", true)
	assertHasDecl(t, infos, DeclCategoryHelper, "init", "", true)
	assertHasDecl(t, infos, DeclCategoryVar, "anchoredInit", "", true)
	assertHasDecl(t, infos, DeclCategoryVar, "embedded", "", true)
	assertHasDecl(t, infos, DeclCategoryVar, "movable", "", false)
}

func TestReceiverNormalization_StripsPointerAndTypeArgs(t *testing.T) {
	src := `package p

type T[P any] struct{}

func (t *T[P]) M() {}
`

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "in.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	infos := ClassifyTopLevelDecls(f)
	assertHasDecl(t, infos, DeclCategoryMethodPublic, "M", "T", false)
}

func TestBuildReorderPlan_AnchorsKeptMovablesSorted(t *testing.T) {
	src := `package p

import "fmt"

func helperB() {}

func (a *A) z() {}

type A struct{}

func (a *A) a() {}

type B struct{}

func (b *B) A() {}

var z int

const C = 1

func NewA() A { return A{} }

func (b *B) b() {}

var anchored = 1
`

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "in.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	infos := ClassifyTopLevelDecls(f)
	plan := BuildReorderPlan(infos)

	if len(plan.Anchors) != 1 {
		t.Fatalf("expected 1 anchor, got %d", len(plan.Anchors))
	}
	var anchoredInfo *DeclInfo
	for i := range infos {
		if infos[i].Category == DeclCategoryVar && infos[i].NameSortKey == "anchored" {
			anchoredInfo = &infos[i]
			break
		}
	}
	if anchoredInfo == nil {
		t.Fatalf("expected to find anchored var decl")
	}
	if !anchoredInfo.Immovable {
		t.Fatalf("expected anchored var to be immovable")
	}
	if _, ok := plan.Anchors[anchoredInfo.OriginalIndex]; !ok {
		t.Fatalf("expected anchors to contain original index %d", anchoredInfo.OriginalIndex)
	}

	gotCats := make([]DeclCategory, 0, len(plan.Movables))
	gotKeys := make([]string, 0, len(plan.Movables))
	for _, m := range plan.Movables {
		gotCats = append(gotCats, m.Category)
		gotKeys = append(gotKeys, m.NameSortKey)
	}

	wantCats := []DeclCategory{
		DeclCategoryImport,
		DeclCategoryConst,
		DeclCategoryVar,
		DeclCategoryType,
		DeclCategoryType,
		DeclCategoryConstructor,
		DeclCategoryMethodPrivate,
		DeclCategoryMethodPrivate,
		DeclCategoryMethodPublic,
		DeclCategoryMethodPrivate,
		DeclCategoryHelper,
	}
	wantKeys := []string{
		"fmt",
		"C",
		"z",
		"A",
		"B",
		"NewA",
		"a",
		"z",
		"A",
		"b",
		"helperB",
	}

	if len(gotCats) != len(wantCats) {
		t.Fatalf("expected %d movables, got %d", len(wantCats), len(gotCats))
	}
	for i := range wantCats {
		if gotCats[i] != wantCats[i] || gotKeys[i] != wantKeys[i] {
			t.Fatalf("movables[%d] = (%s,%s), want (%s,%s)", i, gotCats[i], gotKeys[i], wantCats[i], wantKeys[i])
		}
	}
}

func assertHasDecl(t *testing.T, infos []DeclInfo, cat DeclCategory, nameKey, recvKey string, immovable bool) {
	t.Helper()
	for _, info := range infos {
		if info.Category != cat {
			continue
		}
		if info.NameSortKey != nameKey {
			continue
		}
		if info.ReceiverKey != recvKey {
			continue
		}
		if info.Immovable != immovable {
			continue
		}
		return
	}
	t.Fatalf("did not find decl cat=%s name=%q recv=%q immovable=%v", cat, nameKey, recvKey, immovable)
}
