

CARTRIDGE = sdk
GBA_LINKER = ./config/gba.ld
BOOTSTRAP = ./config/bootstrap.S
EMULATOR_REPO = git@github.com:YannMagnin/ayyboy-advance.git
EMULATOR_DIR = ./ayyboy-advance
EMULATOR_BIOS = ./config/gba_bios.bin
EMULATOR_BIN = emulator

# TMP FILE
ELF_FILE = project.elf
BIN_FILE = project.bin
GBA_FILE = project.gba


all: build

sdk:
	@go build -C cartridge -o $(CARTRIDGE)
	@mv ./cartridge/$(CARTRIDGE) ./$(CARTRIDGE)

build: sdk
	@arm-none-eabi-gcc -mcpu=arm7tdmi -mlittle-endian -nostdlib -T $(GBA_LINKER) -o $(ELF_FILE) $(BOOTSTRAP)
	@arm-none-eabi-objcopy -O binary $(ELF_FILE) $(BIN_FILE)
	@./$(CARTRIDGE) hdr gen -o $(GBA_FILE) -b $(BIN_FILE)

$(EMULATOR_BIN):
	@test -d $(EMULATOR_DIR) || git clone $(EMULATOR_REPO) $(EMULATOR_DIR)
	@cp $(EMULATOR_BIOS) $(EMULATOR_DIR)/external/gba_bios.bin
	@cd $(EMULATOR_DIR) && cargo build --release
	@cp $(EMULATOR_DIR)/target/release/ayydbg ./$(EMULATOR_BIN)

run: build $(EMULATOR_BIN)
	@./$(EMULATOR_BIN) --rom ./$(GBA_FILE)

clean:
	@rm $(ELF_FILE)
	@rm $(BIN_FILE)
	@echo "tmp file cleaned"

fclean: clean
	rm $(CARTRIDGE)
	@rm $(GBA_FILE)
	@echo "cleaned"

.PHONY: all
