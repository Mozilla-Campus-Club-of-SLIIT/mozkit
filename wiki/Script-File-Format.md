# Script File Format

[← Back to Home](Home.md)

Every Mozkit script is a single TOML file. Built-in scripts live in `scripts/`; custom scripts can live anywhere under the directory you launch mozkit from.

## Minimal script

```toml
title = "My setup"
description = "What this script does, in one sentence."

[[action]]
description = "Show a greeting"
tool = "bash"
arguments = ["echo", "hello"]
```

## File fields

| Field | Type | Required | Meaning |
|---|---|---|---|
| `title` | string | yes | Shown in the home list and breadcrumb. |
| `description` | string | yes | Shown under the title. |
| `[[action]]` | table array | yes, at least one | One step in the script. |

## Action fields

| Field | Type | Required | Meaning |
|---|---|---|---|
| `description` | string | yes | Human-readable step shown in the preview and overview. |
| `tool` | string | yes | Tool to run. `bash` is the fallback. |
| `arguments` | array of strings | yes | Arguments passed to the tool. |
| `sudo` | boolean | no | Run this action with administrator rights. Defaults to `false`. |
| `[[action.field]]` | table array | only for `form` | Input fields for the `form` tool. |

The overview shows `tool` and `arguments` exactly as written, including `{{placeholders}}`, so users can review a script before running it.

## Example with sudo and install overrides

```toml
title = "Developer essentials"
description = "Install a few tools and write a small config."

[[action]]
description = "Install Visual Studio Code"
tool = "install"
arguments = ["dnf:vs-code", "xbps:vscode", "code"]
sudo = true

[[action]]
description = "Write the editor config"
tool = "write"
arguments = ["~/.config/mozkit/editor.conf", "editor=code\n"]
```

`install` takes overrides as `{manager}:{package}` and the last argument as the default package name. The example installs `code` on pacman/apt, `vs-code` on dnf, and `vscode` on xbps.

## Form variables

Use the `form` tool to ask for values while the script runs. Each field has a `name`, a `label`, and an optional `default`.

```toml
[[action]]
description = "Ask for the project details"
tool = "form"

[[action.field]]
name = "name"
label = "Your name"
default = "friend"

[[action.field]]
name = "editor"
label = "Editor command"
default = "nano"

[[action]]
description = "Write a greeting"
tool = "write"
arguments = ["~/.config/mozkit/greeting.txt", "Hello {{name}}, your editor is {{editor}}."]
```

- `{{name}}` is replaced with the answer to the field called `name`.
- The replacement applies to every later action in the same script.
- The overview keeps showing `{{name}}`, not the value, so the preview stays stable.
- Pressing `esc` in a form cancels the form and stops the script.

Field names should be simple identifiers (letters, digits, `_`). Keep labels short; they are shown in the TUI.

## Paths

- `~` is expanded for every tool.
- Relative paths are resolved from the directory where mozkit is running.
- Actions that write to system paths should set `sudo = true`.

## Validation

Mozkit rejects a script before running anything if:

- `title` or `description` is missing.
- There are no `[[action]]` entries.
- An action is missing `description`, `tool`, or `arguments`.
- The TOML itself is malformed.

Built-in scripts fail at startup. Custom scripts show the error on the home screen and return you there.

## Next

- [Tools](Tools.md) — every tool and its arguments.
- [Extending Mozkit](Extending-Mozkit.md) — add a built-in script or run a custom one.
