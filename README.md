# GBA_EPITECH

A from-scratch Game Boy Advance project: a bare-metal ROM written in Zig (with a small ARM assembly bootstrap and C font data), plus a Go command-line SDK that turns the compiled binary into a bootable `.gba` cartridge and runs it in an emulator.

## What's in the repo

| Path | Description |
| --- | --- |
| `rom/` | The GBA program. Zig sources (`src/main.zig`), a small graphics/text library (`lib/`: screen, colors, drawing, `printf`-like text printing), C headers (`include/`), the ARM bootstrap (`bootstrap.S`), the linker script (`gba.ld`) and the `build.zig` build script targeting `arm-gba`. |
| `cartridge/` | The `sdk` tool, written in Go. Subcommands: `hdr` (generate/dump the GBA cartridge header: logo, title, game code, checksum, ...), `conv` (convert a font image into a C font file), `build` and `emu` (wrappers around `make build` / `make run`). |
| `assets/` | Font source image (`font16x6.png`) and `assets.toml` describing how it is converted into the monospace and proportional fonts in `rom/lib/fonts/`. |
| `Makefile` | Glue for everything: builds the SDK, the ROM, the cartridge, and fetches/builds/launches the emulator. |
| `flake.nix` | Optional Nix dev shell with the ARM binutils and the libraries the emulator's GUI needs. |
| `.pre-commit-config.yaml` | Pre-commit hooks (`go test`, `gofmt`, `golangci-lint`, conventional commit messages, basic file checks). |

## Dependencies

Required to build and run through the `Makefile`:

- **Zig 0.17.1** — compiles the ROM (`rom/build.zig`, `minimum_zig_version = 0.17.1`). It also compiles the C font files and the assembly bootstrap, so no separate C cross-compiler is needed.
- **Go >= 1.26** — builds the `sdk` tool in `cartridge/`. Go modules ([BurntSushi/toml](https://github.com/BurntSushi/toml), [gonutz/xcf](https://github.com/gonutz/xcf)) are downloaded automatically.
- **make** — drives the build.
- **GBA BIOS** — `gba_bios.bin` at the repository root (git-ignored, you must provide it). It is copied into the emulator's `external/` directory.
- **git** and **SSH access to GitHub** — the emulator ([ayyboy-advance](https://github.com/YannMagnin/ayyboy-advance)) is cloned over `git@github.com:...`.
- **Cargo / Rust** — builds the `ayyboy-advance` emulator (`ayydbg`).

Optional:

- **arm-none-eabi-binutils** (`arm-none-eabi-objdump`) — only used to generate the `game.map` file when the map option is enabled in `rom/build.zig`.
- **pre-commit**, **golangci-lint**, **gofmt** — for the commit hooks.
- **Nix** — `nix develop` provides `gcc-arm-embedded` and the Wayland/X11/OpenGL/Vulkan libraries the emulator needs at runtime. Zig, Go and Cargo are expected to be installed on your system.

## Usage

```sh
make          # build the sdk, the ROM and the cartridge -> ./game.gba
make run      # build everything and launch the game in the emulator
make fonts    # regenerate rom/lib/fonts/*.c from assets/assets.toml
make clean    # remove game.gba
make fclean   # also remove the sdk and emulator binaries
```

## Building the emulator

`make run` (and the `emulator` rule it depends on) sets the emulator up automatically:

1. If the `ayyboy-advance/` directory doesn't exist yet, it is cloned from its repository.
2. The GBA BIOS `./gba_bios.bin` is copied into `ayyboy-advance/external/gba_bios.bin`, where the emulator expects it.
3. The emulator is built with `cargo build --release`.
4. The resulting `ayydbg` binary is copied to the project root as `emulator`.

This rule only runs when the `./emulator` binary is missing. Run `make fclean` (or delete `./emulator`) to force a rebuild.

## Thanks

Thanks to [Yann Magnin](https://github.com/YannMagnin), who created this project at Epitech, and whose [ayyboy-advance](https://github.com/YannMagnin/ayyboy-advance) emulator is used to run the ROM.
