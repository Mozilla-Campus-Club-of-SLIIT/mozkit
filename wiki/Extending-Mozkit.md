# Extending Mozkit

[← Back to Home](Home.md)

There are two ways to add a script: run it from disk as a custom script, or add it to `scripts/` so it ships inside the binary.

## Run a custom script (`+`)

1. Save a TOML file anywhere under the directory where you launch mozkit.
2. Start mozkit and press `+` on the home screen.
3. Pick the file from the fuzzy finder and press `enter`.
4. Review the actions, press `ctrl+o` for the exact commands, then confirm and run.

Mozkit searches recursively, skipping `.git`, `node_modules`, and hidden directories. `esc` closes the finder. A broken file shows a friendly error and returns you to the home screen.

Here is a complete custom script:

```toml
title = "My first setup"
description = "Install a couple of things and write a config."

[[action]]
description = "Ask for your name"
tool = "form"

[[action.field]]
name = "name"
label = "What should we call you?"
default = "friend"

[[action]]
description = "Install Git"
tool = "install"
arguments = ["git"]
sudo = true

[[action]]
description = "Write a greeting"
tool = "write"
arguments = ["~/.config/mozkit/greeting.txt", "Hello {{name}}!\n"]
```

Save it as `my-setup.toml`, launch mozkit from that folder, and press `+`.

## Add a built-in script

1. Add `my-script.toml` directly to `scripts/`. The directory is flat — do not create subdirectories or categories.
2. Follow the [Script File Format](Script-File-Format.md).
3. Rebuild with `mise run build` or run with `mise run dev`.
4. The script appears in the home list, sorted by title.

`scripts/scripts.go` uses `//go:embed *`, so every `.toml` file in `scripts/` is embedded into the binary.

## Naming and titles

- Use lowercase, hyphenated file names: `my-script.toml`.
- Titles are user-facing and sorted case-insensitively.
- Descriptions should say what the script does, not how it does it.
- Keep one script per file.

## Safety checklist

- Use a dedicated tool instead of `bash` when possible.
- Set `sudo = true` only on actions that actually need administrator rights.
- Use `form` variables instead of hardcoding personal values.
- Check the overview: it should show exactly what will run.
- Never put secrets in a script. They end up in the TOML and in the overview.

## Related pages

- [Script File Format](Script-File-Format.md)
- [Tools](Tools.md)
- [Getting Started](Getting-Started.md)
