# Engine & Data Model

[← Back to Home](Home.md)

The engine turns TOML files into Go structs and runs their actions.

## Data model

```go
type Item struct {
    TitleStr string `toml:"title"`
    DescStr  string `toml:"description"`
    Target   string `toml:"target"`
    FromDisk bool   `toml:"-"`
}

type Script struct {
    Title       string   `toml:"title"`
    Description string   `toml:"description"`
    Actions     []Action `toml:"action"`
}

type Action struct {
    Description string   `toml:"description"`
    Tool        string   `toml:"tool"`
    Arguments   []string `toml:"arguments"`
    Sudo        bool     `toml:"sudo"`
    Fields      []Field  `toml:"field"`
}

type Field struct {
    Name    string `toml:"name"`
    Label   string `toml:"label"`
    Default string `toml:"default"`
}
```

`Item` is the small menu model. `Target` is the embedded file name or the absolute path on disk. `FromDisk` is not part of TOML; the finder sets it at runtime.

## Loading

- `ScriptList()` — reads the root of the embedded `scripts` FS, decodes every `.toml`, sets `Target` to the file name, validates it, and sorts by title.
- `LoadScript(path)` — reads and decodes an embedded script.
- `LoadScriptFromDisk(path)` — reads a user-picked script and returns a friendly error instead of exiting the process.
- `DiscoverScripts()` — walks the launch directory and returns every `.toml` path, skipping `.git`, `node_modules`, and hidden directories.

`parseScript` is the shared validation step for custom scripts. It checks the TOML syntax and the required `title`, `description`, and at least one action.

## Action execution

The action's `tool` field selects a tool from `internal/engine/tools/`. `bash` is the fallback. Tools receive `arguments` and return combined output plus an error.

Before an action runs, Mozkit:

1. Substitutes any `{{name}}` values collected by earlier `form` actions.
2. Checks whether the action needs privilege (`sudo = true`) and asks for the sudo password if the session has not been authenticated yet.
3. Runs the tool and appends its output to the viewport.

The overview uses the original action data, so it always shows `{{name}}` placeholders rather than the user's answers.

## Validation rules

A script is rejected before anything runs when:

- `title`, `description`, or the action list is missing.
- An action is missing `description`, `tool`, or `arguments`.
- The tool is unknown or its arguments do not match what the tool expects.
- The TOML itself is malformed.

Embedded scripts fail at startup. Custom scripts show the error in the home-screen banner and return you home.

## Related pages

- [Script File Format](Script-File-Format.md)
- [Tools](Tools.md)
- [Architecture](Architecture.md)
