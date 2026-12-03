
CARTRIDGE = sdk

# Emulator
EMULATOR_REPO = git@github.com:YannMagnin/ayyboy-advance.git
EMULATOR_DIR = ./ayyboy-advance
EMULATOR_BIOS = ./gba_bios.bin
EMULATOR_BIN = emulator

GBA_FILE=./project.gba

all: build

sdk:
	@go build -C cartridge -o $(CARTRIDGE)
	@mv ./cartridge/$(CARTRIDGE) ./$(CARTRIDGE)


build: sdk
	@cd ./rom/; make GBA_FILE=$(GBA_FILE) CARTRIDGE=../sdk
	@mv ./rom/$(GBA_FILE) $(GBA_FILE)

# Emulator
$(EMULATOR_BIN):
	@test -d $(EMULATOR_DIR) || git clone $(EMULATOR_REPO) $(EMULATOR_DIR)
	@cp $(EMULATOR_BIOS) $(EMULATOR_DIR)/external/gba_bios.bin
	@cd $(EMULATOR_DIR) && cargo build --release
	@cp $(EMULATOR_DIR)/target/release/ayydbg ./$(EMULATOR_BIN)

# Project
run: build $(EMULATOR_BIN)
	@./$(EMULATOR_BIN) --rom ./$(GBA_FILE)

clean:
	@rm -f $(CARTRIDGE)
	@rm -f $(EMULATOR_BIN)
	@echo "tmp file cleaned"

fclean: clean
	@rm $(GBA_FILE)
	@cd ./rom; make fclean
	@echo "cleaned"

.PHONY: all
