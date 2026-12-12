# Tech Stack

[← Back to Home](Home.md)

Mozkit is written entirely in [**Go**](https://go.dev) and depends on the [charm.land](https://charm.land) terminal-UI ecosystem ([Bubbletea](https://github.com/charmbracelet/bubbletea), [Lip Gloss](https://github.com/charmbracelet/lipgloss)) plus one [TOML parser](https://github.com/BurntSushi/toml). It compiles to a single binary with no runtime services or databases.

## Direct dependencies

| Module | Package | Role in Mozkit |
|---|---|---|
| `charm.land/bubbletea/v2` | `tea` | The Elm-architecture event loop (Model / Update / View) that drives the whole app. `main.go` builds a `tea.Program` from the root `Model` and calls `.Run()`. |
| `charm.land/bubbles/v2` | `list`, `viewport` | Pre-built widgets: `list.Model` powers the home menu and custom-script finder; `viewport.Model` powers the scrollable preview/execution screen. |
| `charm.land/lipgloss/v2` | `lipgloss` | Styling and layout — colours, padding, borders, `JoinVertical`/`JoinHorizontal` for composing the header/body/footer. |
| `github.com/BurntSushi/toml` | `toml` | Decodes every `.toml` file (scripts, actions, form fields) into Go structs. |

## Indirect dependencies

These are pulled in by the Charm libraries: `atotto/clipboard`, `charmbracelet/colorprofile`, `charmbracelet/ultraviolet`, `charmbracelet/x/ansi`, `charmbracelet/x/term`, `charmbracelet/x/termios`, `charmbracelet/x/windows`, `clipperhouse/displaywidth`, `clipperhouse/uax29/v2`, `lucasb-eyer/go-colorful`, `mattn/go-runewidth`, `muesli/cancelreader`, `rivo/uniseg`, `sahilm/fuzzy` (powers the `/` fuzzy search in list filtering), `xo/terminfo`, `golang.org/x/sync`, `golang.org/x/sys`.

## Go standard library usage

- `embed` — `scripts/scripts.go` uses `//go:embed *` to bundle the flat `scripts/` directory into the compiled binary.
- `os`, `fmt` — error reporting and exit codes when embedded scripts are missing or malformed.
- `path/filepath` — recursive custom-script discovery from the launch directory.
- `os/exec` — runs the `bash` fallback tool and privileged commands.
- `net/http` — used by the `download` tool.

## Why this stack

- **Bubbletea's Model/Update/View pattern** maps cleanly onto a stack-based menu navigator: the root `Model` just swaps out which `Page` it is currently delegating to.
- **TOML + `embed`** means non-programmers can contribute new setup scripts as plain data files, without touching Go code, while still shipping as a single portable binary.
- **Custom scripts at runtime** keep the same TOML format, so a script can be tested from disk and then dropped into `scripts/` to ship with the binary.
