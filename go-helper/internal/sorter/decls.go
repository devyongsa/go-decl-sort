package sorter

import (
	"go/ast"
	"go/token"
	"sort"
	"strconv"
	"strings"
)

type DeclCategory string

const (
	DeclCategoryImport        DeclCategory = "import"
	DeclCategoryConst         DeclCategory = "const"
	DeclCategoryVar           DeclCategory = "var"
	DeclCategoryType          DeclCategory = "type"
	DeclCategoryConstructor   DeclCategory = "constructor"
	DeclCategoryMethodPublic  DeclCategory = "method-public"
	DeclCategoryMethodPrivate DeclCategory = "method-private"
	DeclCategoryHelper        DeclCategory = "helper"
)

type DeclInfo struct {
	Decl          ast.Decl
	Category      DeclCategory
	NameSortKey   string
	ReceiverKey   string
	Immovable     bool
	OriginalIndex int
}

func ClassifyTopLevelDecls(f *ast.File) []DeclInfo {
	infos := make([]DeclInfo, 0, len(f.Decls))
	for i, d := range f.Decls {
		infos = append(infos, classifyDecl(i, d))
	}
	return infos
}

func classifyDecl(originalIndex int, d ast.Decl) DeclInfo {
	info := DeclInfo{
		Decl:          d,
		OriginalIndex: originalIndex,
	}

	switch decl := d.(type) {
	case *ast.GenDecl:
		info.Category = categoryForGenDecl(decl.Tok)
		info.NameSortKey = nameKeyForGenDecl(decl)
		info.Immovable = genDeclIsImmovable(decl)
		return info
	case *ast.FuncDecl:
		info.NameSortKey = decl.Name.Name
		info.Immovable = funcDeclIsImmovable(decl)
		if decl.Recv != nil {
			info.ReceiverKey = receiverTypeKey(decl)
			if token.IsExported(decl.Name.Name) {
				info.Category = DeclCategoryMethodPublic
			} else {
				info.Category = DeclCategoryMethodPrivate
			}
			return info
		}

		if isConstructorDecl(decl) {
			info.Category = DeclCategoryConstructor
		} else {
			info.Category = DeclCategoryHelper
		}
		return info
	default:
		info.Category = DeclCategoryHelper
		return info
	}
}

func categoryForGenDecl(tok token.Token) DeclCategory {
	switch tok {
	case token.IMPORT:
		return DeclCategoryImport
	case token.CONST:
		return DeclCategoryConst
	case token.VAR:
		return DeclCategoryVar
	case token.TYPE:
		return DeclCategoryType
	default:
		return DeclCategoryHelper
	}
}

func nameKeyForGenDecl(d *ast.GenDecl) string {
	if len(d.Specs) == 0 {
		return ""
	}

	switch spec := d.Specs[0].(type) {
	case *ast.ImportSpec:
		return importPathKey(spec)
	case *ast.ValueSpec:
		if len(spec.Names) == 0 {
			return ""
		}
		return spec.Names[0].Name
	case *ast.TypeSpec:
		return spec.Name.Name
	default:
		return ""
	}
}

func importPathKey(spec *ast.ImportSpec) string {
	if spec.Path == nil {
		return ""
	}
	p, err := strconv.Unquote(spec.Path.Value)
	if err != nil {
		return spec.Path.Value
	}
	return p
}

func genDeclIsImmovable(d *ast.GenDecl) bool {
	if hasGoDirectiveInCommentGroup(d.Doc) {
		return true
	}
	for _, spec := range d.Specs {
		switch s := spec.(type) {
		case *ast.ValueSpec:
			if hasGoDirectiveInCommentGroup(s.Doc) {
				return true
			}
		case *ast.TypeSpec:
			if hasGoDirectiveInCommentGroup(s.Doc) {
				return true
			}
		case *ast.ImportSpec:
			if hasGoDirectiveInCommentGroup(s.Doc) {
				return true
			}
		}
	}

	if isCgoImportDecl(d) {
		return true
	}
	if isVarDeclWithInitializer(d) {
		return true
	}

	return false
}

func funcDeclIsImmovable(d *ast.FuncDecl) bool {
	if hasGoDirectiveInCommentGroup(d.Doc) {
		return true
	}
	if d.Recv == nil && d.Name != nil && d.Name.Name == "init" {
		return true
	}
	return false
}

func hasGoDirectiveInCommentGroup(cg *ast.CommentGroup) bool {
	if cg == nil {
		return false
	}
	for _, c := range cg.List {
		text := strings.TrimSpace(c.Text)
		if strings.HasPrefix(text, "//go:") {
			return true
		}
	}
	return false
}

func isCgoImportDecl(d *ast.GenDecl) bool {
	if d.Tok != token.IMPORT {
		return false
	}
	for _, spec := range d.Specs {
		is, ok := spec.(*ast.ImportSpec)
		if !ok {
			continue
		}
		if importPathKey(is) == "C" {
			return true
		}
	}
	return false
}

func isVarDeclWithInitializer(d *ast.GenDecl) bool {
	if d.Tok != token.VAR {
		return false
	}
	for _, spec := range d.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		if len(vs.Values) > 0 {
			return true
		}
	}
	return false
}

func receiverTypeKey(d *ast.FuncDecl) string {
	if d.Recv == nil || len(d.Recv.List) == 0 {
		return ""
	}
	return normalizeTypeKey(d.Recv.List[0].Type)
}

func normalizeTypeKey(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.StarExpr:
		return normalizeTypeKey(e.X)
	case *ast.IndexExpr:
		return normalizeTypeKey(e.X)
	case *ast.IndexListExpr:
		return normalizeTypeKey(e.X)
	case *ast.ParenExpr:
		return normalizeTypeKey(e.X)
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	default:
		return ""
	}
}

func isConstructorDecl(d *ast.FuncDecl) bool {
	if d == nil || d.Recv != nil || d.Name == nil {
		return false
	}
	name := d.Name.Name
	if !strings.HasPrefix(name, "New") || len(name) <= len("New") {
		return false
	}

	typeSuffix := name[len("New"):]
	if typeSuffix == "" {
		return false
	}
	if !token.IsExported(typeSuffix) {
		return false
	}

	if d.Type == nil || d.Type.Results == nil || len(d.Type.Results.List) == 0 {
		return false
	}

	ret := d.Type.Results.List[0].Type
	retType := normalizeTypeKey(ret)
	return retType == typeSuffix
}

type ReorderPlan struct {
	Anchors  map[int]DeclInfo
	Movables []DeclInfo
}

func BuildReorderPlan(infos []DeclInfo) ReorderPlan {
	plan := ReorderPlan{
		Anchors: make(map[int]DeclInfo),
	}
	for _, info := range infos {
		if info.Immovable {
			plan.Anchors[info.OriginalIndex] = info
			continue
		}
		plan.Movables = append(plan.Movables, info)
	}

	sort.SliceStable(plan.Movables, func(i, j int) bool {
		a, b := plan.Movables[i], plan.Movables[j]
		ra, rb := categoryRank(a.Category), categoryRank(b.Category)
		if ra != rb {
			return ra < rb
		}

		if isMethodCategory(a.Category) && isMethodCategory(b.Category) {
			if a.ReceiverKey != b.ReceiverKey {
				return a.ReceiverKey < b.ReceiverKey
			}
			ka, kb := methodKindRank(a.Category), methodKindRank(b.Category)
			if ka != kb {
				return ka < kb
			}
			if a.NameSortKey != b.NameSortKey {
				return a.NameSortKey < b.NameSortKey
			}
			return false
		}

		if a.NameSortKey != b.NameSortKey {
			return a.NameSortKey < b.NameSortKey
		}
		return false
	})

	return plan
}

func categoryRank(cat DeclCategory) int {
	switch cat {
	case DeclCategoryImport:
		return 1
	case DeclCategoryConst:
		return 2
	case DeclCategoryVar:
		return 3
	case DeclCategoryType:
		return 4
	case DeclCategoryConstructor:
		return 5
	case DeclCategoryMethodPublic:
		return 6
	case DeclCategoryMethodPrivate:
		return 6
	case DeclCategoryHelper:
		return 7
	default:
		return 100
	}
}

func isMethodCategory(cat DeclCategory) bool {
	return cat == DeclCategoryMethodPublic || cat == DeclCategoryMethodPrivate
}

func methodKindRank(cat DeclCategory) int {
	switch cat {
	case DeclCategoryMethodPublic:
		return 0
	case DeclCategoryMethodPrivate:
		return 1
	default:
		return 100
	}
}
