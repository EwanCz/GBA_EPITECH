
CARTRIDGE = sdk

# Emulator
EMULATOR_REPO = git@github.com:YannMagnin/ayyboy-advance.git
EMULATOR_DIR = ./ayyboy-advance
EMULATOR_BIOS = ./gba_bios.bin
EMULATOR_BIN = emulator

GBA_FILE=./game.gba

all: gba

sdk:
	@go build -C cartridge -o $(CARTRIDGE)
	@mv ./cartridge/$(CARTRIDGE) ./$(CARTRIDGE)

gba: sdk
	@cd ./rom/; zig build -Drelease
	@./$(CARTRIDGE) hdr gen -o $(GBA_FILE) -b ./rom/zig-out/bin/game.bin

fonts: sdk
	./sdk conv -o ./rom/romLib/src/fonts/ -- assets/assets.toml

# Emulator
$(EMULATOR_BIN):
	@test -d $(EMULATOR_DIR) || git clone $(EMULATOR_REPO) $(EMULATOR_DIR)
	@cp $(EMULATOR_BIOS) $(EMULATOR_DIR)/external/gba_bios.bin
	@cd $(EMULATOR_DIR) && cargo build --release
	@cp $(EMULATOR_DIR)/target/release/ayydbg ./$(EMULATOR_BIN)

# Project
run: gba $(EMULATOR_BIN)
	@./$(EMULATOR_BIN) --rom ./$(GBA_FILE)

clean:
	@rm -f $(GBA_FILE)
	@echo "tmp file cleaned"

fclean: clean
	@rm -f $(CARTRIDGE)
	@rm -f $(EMULATOR_BIN)
	@echo "cleaned"

.PHONY: all
