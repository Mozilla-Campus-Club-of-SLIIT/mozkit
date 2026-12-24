```
//// sliitmozilla.org                                                                        
//// ██████  ██████  ███████ ███████  ███████████████  ████     ██████  ████  ████ ████ ████
//// ██████  ██████  ███████ ███████  ███████████████  ████   ██████    ████  ████ ████ ████
//// █  ████  █████  ████       ████          ███████  ████  █████      ████       ████
//// ██  ████  ████  ████       ████      ███████      ████ ████        ████       ████
//// ███  ███  ████  ████       ████   ██████          ████  █████      ████       ████
//// ████  █   ████  ███████ ███████  ███████████████  ████   ██████    ████       ████
//// ████      ████  ███████ ███████  ███████████████  ████     ██████  ████       ████
```

Ditch the messy bash scripts. Run setup scripts and configure your environment entirely from your keyboard, wrapped in a beautiful terminal interface.

## Features

- **Self-Contained:** A single Go binary. No databases, no hidden services, no nonsense.
- **Keyboard Native:** Keep your hands on the home row. Navigate your entire setup without ever reaching for the mouse.
- **Declarative:** All scripts live in flat, readable TOML files under `scripts/`, embedded right into the build.
- **Hackable:** Run the baked-in defaults out of the box, or press `+` to run your own external TOML script at runtime.
- **Safety First:** Preview every action, inspect the exact commands with `ctrl+o`, and type a funny confirmation phrase before anything runs.
- **Smooth as Butter:** Built on the Charm Bubbletea v2 ecosystem for a flawless, Elm-style terminal experience.

## How it looks

<p align="center">
  <img width="1366" alt="Mozkit home screen" src=".github/assets/mozkit-demo.png" />
</p>

## Installation

Build from source with [mise](https://mise.jdx.dev), which installs the pinned Go toolchain and injects the version. First, install mise by following the [official instructions](https://mise.jdx.dev/installing-mise.html). Then:
```bash
git clone https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit.git
cd mozkit
mise install      # installs the pinned Go version
mise run dev      # run mozkit (shows mozkit://तुर/0.3.1/)
mise run build    # build ./mozkit (shows mozkit://तुर/0.3.1/)
```
The version and codename come from `[vars]` in `mise.toml`. Change them there, or override per run: `mise run build 0.4.0 SomeName`.

### Without mise

Install the Go version pinned under `[tools]` in [`mise.toml`](mise.toml), then run the commands below from the repo root. Take the version and codename values from `[vars]` in `mise.toml`.
```bash
PKG=github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/internal/version
LDFLAGS="-X $PKG.Version=0.3.1 -X $PKG.CodeName=तुर"

# dev (run)
go run -ldflags "$LDFLAGS" ./cmd/mozkit

# build
go build -ldflags "$LDFLAGS" -o mozkit ./cmd/mozkit
```
Leaving out `-ldflags` works too, but the breadcrumb then shows the defaults (`mozkit://sixSeven/67.67.67/`).

Alternatively, install with the Go toolchain:
```bash
go install github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/cmd/mozkit@latest
```
This skips the injection, so the breadcrumb falls back to the defaults: `mozkit://sixSeven/67.67.67/`.

## Run a custom script

Mozkit can run a TOML script straight from disk, no rebuild required.

Create a script anywhere under the directory you launch mozkit from:

```toml
title = "My first setup"
description = "A tiny script to prove the custom-script flow works."

[[action]]
description = "Say hello"
tool = "bash"
arguments = ["echo", "hello from mozkit"]
```

Then start mozkit from that directory, press `+` on the home screen, and pick your `.toml` file from the fuzzy finder.

Mozkit searches recursively from the launch directory, skipping `.git`, `node_modules`, and hidden directories. `esc` closes the finder. A broken script shows a friendly error and takes you back home instead of crashing the app. Custom scripts go through exactly the same preview, overview, and confirmation flow as the embedded ones.

## Preview and confirmation

Opening a script shows what it will do before anything runs.

- Press `ctrl+o` to toggle the overview. The overview lists every action's tool and arguments exactly as they will run.
- Press `enter` to open the confirmation popup, then type the funny phrase it shows. The phrase is random and must match exactly.
- Press `esc` to close the popup or go back. Nothing runs until the phrase is accepted.

## Scripts

Embedded scripts live directly in [`scripts/`](scripts) — one flat directory, one `.toml` file per script, no categories. Every script has a `title`, a `description`, and one or more `[[action]]` tables:

```toml
title = "Example"
description = "What this script sets up."

[[action]]
description = "Install a package"
tool = "bash"
arguments = ["apt-get", "install", "-y", "code"]
sudo = true
```

The full TOML schema lives in [Script File Format](https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/wiki/Script-File-Format), the tool list (`install`, `write`, `delete`, `download`, `appendToFile`, `preappendToFile`, `addToPath`, `form`) in [Tools](https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/wiki/Tools), and the custom-script guide in [Extending Mozkit](https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/wiki/Extending-Mozkit).

## Contributing
Got a killer new script you want to share with the world? Hit up the [wiki](https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/wiki) for the rundown on how to write scripts using TOML, whip one up, and open a PR. We'd love to include it. If you're looking to squash bugs or add core engine features, check out our **[contributing guide](CONTRIBUTING.md)** to jump right in — it also shows how to add a funny confirmation phrase.

## Whatcha think?
We'd love to hear your thoughts on this project. Need help writing your own setup scripts or figuring out the architecture? We gotchu.
First, dive into the **[Mozkit Wiki](https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit/wiki)** for the full breakdown and TOML schemas. Still stuck or just want to chat? You can find us on: **[Discord](https://discord.gg/VD4jwG7QF)**

## License
**[Mozilla Public License Version 2.0](https://github.com/Mozilla-Campus-Club-of-SLIIT/mozkit?tab=MPL-2.0-1-ov-file)**

Built with lots of coffee by the **[Mozilla Campus Club of SLIIT](https://sliitmozilla.org/)**
