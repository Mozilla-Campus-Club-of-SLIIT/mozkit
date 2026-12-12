# Contributing to Mozkit

Thanks for helping make setup less painful. This guide covers the quick stuff; the [wiki](https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/wiki) has the full architecture and script schema.

## Before you start

- Install [mise](https://mise.jdx.dev/installing-mise.html) and run `mise install`.
- Run `mise run fmt`, `mise run lint`, and `go test ./...` before opening a PR.
- Build with `mise run build`.

## Add a script

Scripts are flat TOML files in `scripts/`. Add one file, give it a `title`, `description`, and at least one `[[action]]`, then rebuild. See [Script File Format](https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/wiki/Script-File-Format) and [Tools](https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/wiki/Tools) for the schema.

To try a script without rebuilding, launch mozkit from the folder that contains it and press `+`.

## How to add a funny confirmation phrase

Mozkit asks people to type a random phrase before a script runs. The phrases are plain strings kept in the confirmation phrase list under `internal/assets/`. To add one, append a short, easy-to-type, genuinely funny line to that list and open a PR. Keep it friendly, avoid anything that is hard to type on a keyboard, and don't add duplicates.

## Code changes

- Keep the Bubbletea Model/Update/View pattern.
- Run `mise run fmt` and `mise run lint`.
- Add or update tests when behaviour changes.
- Update the README and wiki when a user-facing feature changes.

## Opening a PR

- Bump `[vars].version` in `mise.toml` (the PR workflow checks it).
- Describe what changed and how you tested it.
- Link the issue if there is one.
