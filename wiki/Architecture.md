# Architecture

[← Back to Home](Home.md)

## Directory layout

```
cmd/mozkit/main.go        Entry point — builds and runs the Bubbletea program

internal/
  ui.go                    Root Model: navigation stack, Update/View, resize handling
  engine/
    load_scripts.go        Reads TOML → Item, Script, Action; validates scripts
    discover.go            Recursively finds .toml files from the launch directory
    tools/                 One file per tool; bash.go is the fallback
  components/
    page.go                Page interface implemented by every screen
    list.go                ListPage — home menu and fuzzy-finder list
    finder.go              FinderPage — custom-script picker (`+`)
    script.go              ScriptPage — preview, overview, confirmation, execution
    header.go              Logo + decorative slashes + breadcrumb bar
    footer.go              Keybinding legend
  assets/
    logo.go                ASCII-art "MOZKIT" logo rendering
    theme.go               Terminal-aware colour palette
  version/
    version.go             Version and codename injected with -ldflags

scripts/
  scripts.go               //go:embed * — embeds the flat scripts directory
  *.toml                   One script per file, no categories
```

## Control flow

```
main.go
  └─ internal.NewModel()
       └─ engine.ScriptList()        // every embedded .toml
       └─ components.NewList(...)    // home menu

tea.Program.Run()
  └─ Model.Update(msg) on every keypress / resize
       ├─ tea.WindowSizeMsg  → store width/height
       ├─ "+" on home        → components.NewFinder() → engine.DiscoverScripts()
       ├─ "enter"            → select a script → components.NewScript()
       ├─ "esc"              → close finder/popup or go home
       └─ ctrl+c             → tea.Quit
  └─ Model.View() on every frame
       └─ renders Header + content.View() + Footer, centered/padded
```

## Navigation model

`internal/ui.go` defines the root `Model`:

```go
type Model struct {
    width   int
    height  int
    content components.Page   // currently displayed screen
    stack   []engine.Item     // breadcrumb trail of selections made so far
}
```

- **Home screen** — `ListPage` populated by `engine.ScriptList()`, showing every embedded script in one sorted list.
- **Enter on a script** — pushes the `Item` onto `stack` and swaps `content` to a new `components.ScriptPage`.
- **`+` on the home screen** — swaps `content` to a `FinderPage` built from `engine.DiscoverScripts()`.
- **Selecting a custom script** — loads it from disk and opens the same `ScriptPage` used by embedded scripts.
- **Esc** — closes the finder or popup, or pops one level off `stack` and returns home.
- The header's breadcrumb (`mozkit://{codename}/{version}/...`) is rendered directly from `stack`'s titles, so it always reflects the current depth.

## Script lifecycle

1. `ScriptList()` reads the root of the embedded `scripts/` FS, decodes every `.toml`, validates `title`, `description`, and `target`, and sorts by title.
2. `+` calls `DiscoverScripts()`, which walks the launch directory, skips `.git`, `node_modules`, and hidden dirs, and returns `.toml` paths.
3. `NewScript()` loads either the embedded file or the disk file. `LoadScriptFromDisk()` returns a friendly error instead of exiting, so a bad custom script does not kill the app.
4. The preview lists action descriptions. `ctrl+o` toggles the overview, which lists each action's tool and arguments.
5. `enter` opens the confirmation popup. The user must type the random phrase exactly; a mismatch keeps the popup open.
6. Actions run in order through the tool registry. `bash` is the fallback. Output streams into a viewport.
7. `esc` in a form or popup cancels the script.

## Tool dispatch

Each action names a tool from the registry in `internal/engine/tools/registry.go`. A tool declares its arguments, argument limits, sudo support, optional validation and run function.

```
parseScript() → tools.Validate() for every action     (when a script is opened)
runAction()   → tools.Run() → prepare() → tool's Run  (during execution)
```

- Embedded and custom scripts share `parseScript()`, so an invalid action rejects the whole script before anything runs.
- `prepare()` checks the tool name, argument count and sudo support, expands `~` in arguments marked `IsPath` (on a copy), then runs the tool's own validation.
- Unknown tools are rejected, never passed to `bash`. `bash` handles its own shell expansion.
- `sudo = true` actions share one `SudoSession`; the script page handles the password prompt.

To add a tool, see [Tools](Tools.md#adding-a-new-tool).

## Rendering pipeline

`Model.View()`:

1. Checks the terminal size against a minimum (101×21) and shows a resize message below that.
2. Renders `components.Header(width, breadcrumbs...)`.
3. Renders the active page between the header and footer.
4. Computes the remaining vertical space and calls `content.SetSize(...)`.
5. Wraps everything in padding and returns a `tea.View` with `AltScreen = true`.

See also: [Components](Components.md) and [Engine & Data Model](Engine-And-Data-Model.md).
