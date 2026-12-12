# Components

[← Back to Home](Home.md)

Every screen implements the small `Page` interface in `internal/components/page.go`:

```go
type Page interface {
    Update(msg tea.Msg) (Page, tea.Cmd)
    View() string
    SetSize(width, height int) Page
}
```

That lets the root `Model` hold a single `content Page` and swap screens without caring which concrete page is active.

## `list.go` — `ListPage`

Wraps `bubbles/list.Model`. It powers the home menu and the custom-script finder. Titles and descriptions use the muted theme colour; the selected item uses the accent colour.

## `finder.go` — `FinderPage`

Builds a `ListPage` from `engine.DiscoverScripts()`. Each item's title is the file name and its description is the absolute path. `Target` is the path on disk and `FromDisk` is `true`, so selecting it loads the script from disk instead of the embedded FS.

## `script.go` — `ScriptPage`

The preview, overview, confirmation, form, and execution screen.

- Holds the loaded `engine.Script`, a `viewport.Model`, the current action index, and the accumulated output.
- The preview lists action descriptions.
- `ctrl+o` toggles the command overview (tool + arguments).
- `enter` opens the confirmation popup; the typed phrase must match.
- A `form` action collects values and substitutes `{{name}}` in later actions.
- `sudo = true` actions use the shared sudo session and show the password popup when needed.
- Results are appended to the output viewport; the next action starts when the previous one finishes.
- `esc` cancels a form or popup; it does not stop an action that is already running.

## `header.go`

Renders the ASCII logo, the decorative `/` bars, and the breadcrumb. The breadcrumb is `mozkit://` + codename + `/` + version + `/` + the titles in the navigation stack.

## `footer.go`

The global keybinding legend: up/down, select, search, back, and quit. `+` and `ctrl+o` are context-specific and documented in the preview/finder screens.

## `internal/assets`

- `logo.go` — the MOZKIT ASCII art.
- `theme.go` — the small colour palette. Colours resolve against the terminal background, so the app respects light and dark terminals.

## `internal/ui.go` — root model

Owns the `content Page`, the breadcrumb `stack`, terminal size, and the error banner. It routes keys that change screens (`+`, `enter`, `esc`, `ctrl+c`) and delegates everything else to the active page.
