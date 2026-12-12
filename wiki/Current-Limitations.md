# Current Limitations

[← Back to Home](Home.md)

- Mozkit is Linux-first. The v1.0 `install` tool supports **pacman**, **apt**, **dnf**, and **xbps**. Other platforms can still use `bash`.
- `install` installs exactly one package per action. Use one action per package.
- `delete` removes files, not directories.
- There is no undo. The confirmation phrase is the safety gate; read the overview first.
- The overview shows the command as written. `form` answers are filled in only when the action runs.
- Custom scripts are discovered from the launch directory only. Mozkit does not watch for new files while it is running.
- Tools are compiled in. There is no plugin system; add a tool in `internal/engine/tools/` and register it.
- The legacy Windows scripts in `scripts/` use `powershell`, `scoop`, and `winget`. These are not part of the v1.0 Linux tool set.
- Terminal size must be at least 101×21. Below that, Mozkit shows a resize message instead of the UI.
