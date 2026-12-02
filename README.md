# GBA_EPITECH

## Dependencies

To build and run everything through the `Makefile`, the following tools must be available:

- **Go** (>= 1.26) — builds the `sdk` cartridge toolchain (`cartridge/`).
- **arm-none-eabi-gcc / arm-none-eabi-objcopy** — cross-compiler and binutils for the ARM7TDMI target, used to build the ROM (`build` rule). Provided by the Nix dev shell (`flake.nix`, `gcc-arm-embedded`) if you use it.
- **Cargo / Rust** (edition 2024) — builds the `ayyboy-advance` emulator/debugger.
- **git** — used to clone the emulator repository automatically.
- **SSH access to GitHub** — the emulator is cloned over `git@github.com:...`, so a GitHub SSH key must be configured.

If you use the provided Nix flake (`nix develop`), the ARM toolchain and the native libraries required by the emulator's GUI (Wayland/X11/OpenGL) are already set up for you. Go and Cargo are expected to be available on your system otherwise.

## Building the emulator

`make run` (and the `emulator` rule it depends on) takes care of setting up the emulator automatically:

1. If the `ayyboy-advance/` directory doesn't exist yet, it is cloned from its repository.
2. The GBA BIOS shipped in this repo at `config/gba_bios.bin` is copied into `ayyboy-advance/external/gba_bios.bin`, where the emulator expects to find it.
3. The emulator is built with `cargo build --release`.
4. The resulting `ayydbg` binary is copied to the project root as `emulator`.

This `emulator` rule only runs when the `./emulator` binary is missing — once built, subsequent `make run` calls skip straight to launching it. Delete `./emulator` (or run `make fclean` if it covers it) to force a rebuild.
