# Mozkit Wiki

**Mozkit** is a terminal UI (TUI) system-setup kit built by the **[Mozilla Campus Club of SLIIT](https://sliitmozilla.org/)**. It runs setup scripts and configures a fresh machine from the keyboard inside a styled terminal interface.

It is a single, self-contained Go binary. All built-in scripts are TOML files embedded at build time. You can also run your own TOML scripts at runtime with `+`. The v1.0 release is codenamed **Tura (तुर)**.

## Pages

- [Getting Started](Getting-Started.md) — install, build, controls, and the custom-script flow
- [Script File Format](Script-File-Format.md) — the TOML schema, actions, form variables, and sudo
- [Tools](Tools.md) — every tool and its arguments
- [Extending Mozkit](Extending-Mozkit.md) — add a built-in script or write a custom one
- [Architecture](Architecture.md) — directory layout, control flow, navigation model
- [Components](Components.md) — walkthrough of each UI component
- [Engine & Data Model](Engine-And-Data-Model.md) — how TOML becomes Go structs and actions
- [Tech Stack](Tech-Stack.md) — libraries and what they do
- [Current Limitations](Current-Limitations.md) — known gaps and v1.0 scope

## Quick Facts

| Fact | Value |
|---|---|
| Version | 0.3.0 (Tura) |
| Language | [Go](https://go.dev/) |
| UI framework | [Charm Bubbletea v2](https://github.com/charmbracelet/bubbletea) (Elm-style Model/Update/View) |
| Styling | [Lip Gloss](https://github.com/charmbracelet/lipgloss) |
| License | [Mozilla Public License 2.0](https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit?tab=MPL-2.0-1-ov-file) |
| Entry point | `cmd/mozkit/main.go` |
| Config format | [TOML](https://toml.io/en), embedded via [`go:embed`](https://pkg.go.dev/embed) |
