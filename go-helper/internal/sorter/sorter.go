package sorter

import (
	"bytes"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
)

func Sort(src []byte) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "stdin.go", src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	if len(f.Decls) == 0 {
		formatted, err := format.Source(src)
		if err != nil {
			return nil, err
		}
		formatted = ensureSingleTrailingNewline(formatted)
		if err := validateParses(formatted); err != nil {
			return nil, err
		}
		return formatted, nil
	}

	infos := ClassifyTopLevelDecls(f)
	plan := BuildReorderPlan(infos)

	prefix, chunks, err := splitSourceIntoDeclChunks(fset, f, src)
	if err != nil {
		return nil, err
	}
	normalizedChunks := make([][]byte, len(chunks))
	for i := range chunks {
		normalizedChunks[i] = normalizeTopLevelChunk(chunks[i])
		if len(normalizedChunks[i]) == 0 {
			return nil, fmt.Errorf("internal: empty chunk after normalization at index %d", i)
		}
	}

	order, err := buildAnchoredOrder(plan, len(chunks))
	if err != nil {
		return nil, err
	}
	infoByOriginalIndex := make(map[int]DeclInfo, len(infos))
	for _, info := range infos {
		infoByOriginalIndex[info.OriginalIndex] = info
	}

	var out bytes.Buffer
	out.Write(prefix)
	for i, originalIndex := range order {
		if originalIndex < 0 || originalIndex >= len(normalizedChunks) {
			return nil, fmt.Errorf("internal: chunk index out of range: %d", originalIndex)
		}
		out.Write(normalizedChunks[originalIndex])

		if i == len(order)-1 {
			continue
		}

		currentInfo, ok := infoByOriginalIndex[originalIndex]
		if !ok {
			return nil, fmt.Errorf("internal: missing decl info for index %d", originalIndex)
		}
		nextOriginal := order[i+1]
		nextInfo, ok := infoByOriginalIndex[nextOriginal]
		if !ok {
			return nil, fmt.Errorf("internal: missing decl info for index %d", nextOriginal)
		}

		out.WriteString(declSeparator(currentInfo, nextInfo))
	}

	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, err
	}
	formatted = ensureSingleTrailingNewline(formatted)
	if err := validateParses(formatted); err != nil {
		return nil, err
	}

	return formatted, nil
}

func validateParses(src []byte) error {
	fset := token.NewFileSet()
	_, err := parser.ParseFile(fset, "stdin.go", src, parser.ParseComments)
	return err
}

func ensureSingleTrailingNewline(src []byte) []byte {
	src = bytes.TrimRight(src, "\n")
	return append(src, '\n')
}

func normalizeTopLevelChunk(chunk []byte) []byte {
	chunk = bytes.TrimLeft(chunk, " \t\r\n")
	chunk = bytes.TrimRight(chunk, " \t\r\n")
	if len(chunk) == 0 {
		return nil
	}
	return chunk
}

func declSeparator(current DeclInfo, next DeclInfo) string {
	_ = current
	_ = next
	return "\n\n"
}
