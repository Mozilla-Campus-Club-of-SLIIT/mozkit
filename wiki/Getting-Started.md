# Getting Started

[← Back to Home](Home.md)

## Requirements

Mozkit is Linux-first. The v1.0 `install` tool targets systems with **pacman**, **apt**, **dnf**, or **xbps**. `bash` is available everywhere and remains the fallback tool.

## Build with mise (recommended)

Install [mise](https://mise.jdx.dev/installing-mise.html), then:

```bash
git clone https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit.git
cd mozkit
mise install
mise run dev
mise run build
```

`mise run dev` runs the app; `mise run build` writes `./mozkit`. Both inject the version and codename from `[vars]` in `mise.toml`, so the breadcrumb reads `mozkit://तुर/0.3.0/`. Override per run:

```bash
mise run build 0.4.0 SomeName
```

## Build without mise

Use the Go version pinned in `mise.toml`, then:

```bash
PKG=github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/internal/version
LDFLAGS="-X $PKG.Version=0.3.0 -X $PKG.CodeName=तुर"

go run -ldflags "$LDFLAGS" ./cmd/mozkit
go build -ldflags "$LDFLAGS" -o mozkit ./cmd/mozkit
```

Without `-ldflags` the breadcrumb shows the defaults: `mozkit://sixSeven/67.67.67/`.

## Controls

| Key | Action |
|---|---|
| `↑` / `k` | Move up |
| `↓` / `j` | Move down |
| `enter` | Open the selected script / accept |
| `/` | Search the current list |
| `+` | Open the custom-script finder (home screen only) |
| `ctrl+o` | Toggle the command overview on the preview screen |
| `esc` | Close the finder or popup, or go back |
| `ctrl+c` | Quit |

## Run a custom script

1. Put a `.toml` file anywhere under the directory where you launch mozkit.
2. Press `+` on the home screen.
3. Pick the file and press `enter`.
4. Review the actions, press `ctrl+o` for the exact commands, then press `enter` and type the confirmation phrase.

Mozkit searches recursively and skips `.git`, `node_modules`, and hidden directories. A broken file shows an error and returns to the home screen. See [Extending Mozkit](Extending-Mozkit.md) for a complete example.

## What happens when a script runs?

1. **Preview** — the script's actions are listed with their descriptions.
2. **Overview** — `ctrl+o` shows every action's `tool` and `arguments`, including `{{placeholders}}`, exactly as they will run.
3. **Confirmation** — `enter` opens a popup with a random phrase. Type it exactly and press `enter` to start. `esc` closes the popup and nothing runs.
4. **Execution** — actions run in order. Output and errors appear in the scrollable output view.

There is no undo. Read the overview before you confirm.

## Next

- [Script File Format](Script-File-Format.md) — build your first script.
- [Tools](Tools.md) — pick the right tool for each action.
