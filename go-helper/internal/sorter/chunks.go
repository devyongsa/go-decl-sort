package sorter

import (
	"fmt"
	"go/ast"
	"go/token"
)

func splitSourceIntoDeclChunks(fset *token.FileSet, f *ast.File, src []byte) ([]byte, [][]byte, error) {
	n := len(f.Decls)
	if n == 0 {
		return src, nil, nil
	}

	rawStarts := make([]int, n)
	for i, d := range f.Decls {
		pos := declChunkStartPos(d)
		off := fset.PositionFor(pos, false).Offset
		if off < 0 || off > len(src) {
			return nil, nil, fmt.Errorf("invalid decl start offset for index %d: %d", i, off)
		}
		rawStarts[i] = off
	}
	for i := 1; i < n; i++ {
		if rawStarts[i] < rawStarts[i-1] {
			return nil, nil, fmt.Errorf("decl start offsets not monotonic: decl %d starts at %d before decl %d at %d", i, rawStarts[i], i-1, rawStarts[i-1])
		}
	}

	starts := make([]int, n)
	starts[0] = rawStarts[0]
	for i := 1; i < n; i++ {
		s := rawStarts[i]
		nl := 0
		for j := s; j > 0 && src[j-1] == '\n'; j-- {
			nl++
		}
		if nl > 1 {
			s -= nl - 1
		}
		if s < 0 || s > rawStarts[i] {
			return nil, nil, fmt.Errorf("invalid adjusted start for decl %d: %d (raw=%d)", i, s, rawStarts[i])
		}
		if s < starts[i-1] {
			s = rawStarts[i]
		}
		starts[i] = s
	}

	ends := make([]int, n)
	for i := 0; i < n-1; i++ {
		ends[i] = starts[i+1]
	}
	ends[n-1] = len(src)
	for i := 0; i < n; i++ {
		if ends[i] < starts[i] {
			return nil, nil, fmt.Errorf("decl %d has negative length chunk: start=%d end=%d", i, starts[i], ends[i])
		}
	}

	prefix := src[:starts[0]]
	chunks := make([][]byte, n)
	for i := 0; i < n; i++ {
		chunks[i] = src[starts[i]:ends[i]]
	}

	return prefix, chunks, nil
}

func declChunkStartPos(d ast.Decl) token.Pos {
	if d == nil {
		return token.NoPos
	}
	switch decl := d.(type) {
	case *ast.FuncDecl:
		if decl.Doc != nil {
			if p := decl.Doc.Pos(); p != token.NoPos {
				return p
			}
		}
		return decl.Pos()
	case *ast.GenDecl:
		if decl.Doc != nil {
			if p := decl.Doc.Pos(); p != token.NoPos {
				return p
			}
		}
		return decl.Pos()
	default:
		return d.Pos()
	}
}

func buildAnchoredOrder(plan ReorderPlan, declCount int) ([]int, error) {
	order := make([]int, declCount)
	movables := plan.Movables
	mi := 0
	for i := 0; i < declCount; i++ {
		if _, ok := plan.Anchors[i]; ok {
			order[i] = i
			continue
		}
		if mi >= len(movables) {
			return nil, fmt.Errorf("internal: not enough movables to fill slot %d", i)
		}
		order[i] = movables[mi].OriginalIndex
		mi++
	}
	if mi != len(movables) {
		return nil, fmt.Errorf("internal: unused movables: used=%d total=%d", mi, len(movables))
	}
	return order, nil
}
