# Go Decl Sort

<img src="./icon.png" width="96" height="96" alt="Go Decl Sort icon">

Go Decl Sort organizes top-level declarations in the active Go file in VS Code.

## Usage

1. Open a `.go` file in the editor.
2. Run `Go Decl Sort: Sort Declarations` from the Command Palette, or use `Cmd+Option+S` on macOS or `Ctrl+Alt+S` on Windows and Linux.
3. Review the reordered declarations. A single **Undo** reverts the sort.

The command sorts the entire active Go file, regardless of the current selection, and skips generated Go files.

### Example

Before sorting

```go
package sample

const B = 2
const A = 1
```

After sorting

```go
package sample

const A = 1

const B = 2
```

## Sort order

The command groups declarations in this order.

1. `package`
2. `import`
3. `const`
4. `var`
5. `type`
6. Constructors identified by the `NewX` naming convention
7. Methods grouped by receiver, with public methods first and names sorted within each group
8. Helper functions

The sorter anchors `init` declarations, declarations with `//go:` directives, cgo `import "C"`, and `var` declarations with initializers. It preserves the order of specs inside grouped `const`, `var`, and `type` blocks.

## License

MIT
