# Go Declarations Sort Spec (v1)

## Purpose

- Define deterministic, safe ordering for top-level Go declarations for the VS Code command.

## Category Order (fixed)

1. package
2. import
3. const
4. var
5. type
6. constructors
7. public methods
8. private methods
9. helper functions

## Sort Keys

- Name sort: Go lexical string compare on identifier; stable tie-breaker = original order.
- Public: exported identifier (starts with uppercase).

## Constructor Heuristic (NewX)

- Constructor func name starts with `New{Type}`.
- First return type is `{Type}` or `*{Type}`.
- Placement: Constructors are in the Constructors section (after all type declarations), not interleaved per type.

## Methods Grouping (by receiver type)

- Group methods by receiver type key; within each receiver:
  - public methods first (name sort)
  - then private methods (name sort)

## Receiver Normalization

- Grouping key unwraps pointers: `*T` -> `T`.
- Generics: `T[P]` -> `T` for grouping.

## Anchors / Immutables

- Do not move:
  - `func init()`
  - any decl with leading `//go:` directive comment
  - cgo `import "C"` decl and its preamble
  - `var` declarations with initializers

## Block Rules

- Do not reorder specs inside `const(...)`, `var(...)`, `type(...)` blocks.

## Generated File Skip Rule

- If file header contains `Code generated` or `DO NOT EDIT`, skip sorting.

## Out of Scope

- No formatter provider / on-save.
- No goimports or import edits.
- No multi-file sorting.

## Verification (must run)

- Count headings (each should appear once):
  - `## Category Order (fixed)`
  - `## Sort Keys`
  - `## Constructor Heuristic (NewX)`
  - `## Methods Grouping (by receiver type)`
  - `## Receiver Normalization`
  - `## Anchors / Immutables`
  - `## Block Rules`
  - `## Generated File Skip Rule`
  - `## Out of Scope`
- ASCII check:
  - `python - <<'PY'`
  - `s = open('docs/decl-sort-spec.md','r',encoding='utf-8').read()`
  - `assert all(ord(ch) < 128 for ch in s)`
  - `print('ASCII OK')`
  - `PY`
