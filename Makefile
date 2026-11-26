

CARTRIDGE = sdk
GBA_LINKER = ./config/gba.ld
BOOTSTRAP = ./config/bootstrap.S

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

run: build
	@mgba $(GBA_FILE)

clean:
	@rm $(ELF_FILE)
	@rm $(BIN_FILE)
	@echo "tmp file cleaned"

fclean: clean
	rm $(CARTRIDGE)
	@rm $(GBA_FILE)
	@echo "cleaned"

.PHONY: all
