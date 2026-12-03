

CARTRIDGE = sdk

# ROM
GBA_LINKER = ./config/gba.ld
CFLAGS = -mcpu=arm7tdmi -mlittle-endian -nostdlib
MAP= -Wl,-Map=gba.map -Wl,--print-memory-usage

SRC = ./config/main.c \
	./config/bootstrap.S
OBJ = $(patsubst %.S,%.o,$(patsubst %.c,%.o,$(SRC)))

# Emulator
EMULATOR_REPO = git@github.com:YannMagnin/ayyboy-advance.git
EMULATOR_DIR = ./ayyboy-advance
EMULATOR_BIOS = ./config/gba_bios.bin
EMULATOR_BIN = emulator

# TMP FILE
ELF_FILE = ./config/project.elf
BIN_FILE = ./config/project.bin
GBA_FILE = ./config/project.gba


all: build

sdk:
	@go build -C cartridge -o $(CARTRIDGE)
	@mv ./cartridge/$(CARTRIDGE) ./$(CARTRIDGE)

# ROM
%.o: %.S
	@arm-none-eabi-gcc $(CFLAGS) -c $< -o $@

%.o: %.c
	@arm-none-eabi-gcc $(CFLAGS) -c $< -o $@

build: sdk $(OBJ)
	@arm-none-eabi-gcc $(CFLAGS) -T $(GBA_LINKER) -o $(ELF_FILE) $(OBJ)
	@arm-none-eabi-objcopy -O binary $(ELF_FILE) $(BIN_FILE)
	@./$(CARTRIDGE) hdr gen -o $(GBA_FILE) -b $(BIN_FILE)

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
	@rm -f $(ELF_FILE)
	@rm -f $(BIN_FILE)
	@rm -f $(OBJ)
	@echo "tmp file cleaned"

fclean: clean
	@rm $(CARTRIDGE)
	@rm $(GBA_FILE)
	@rm $(EMULATOR_BIN)
	@echo "cleaned"

.PHONY: all
