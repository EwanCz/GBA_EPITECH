# ROM
GBA_LINKER = ./gba.ld
CFLAGS = -mcpu=arm7tdmi -mlittle-endian -nostdlib
MAP= -Wl,-Map=gba.map -Wl,--print-memory-usage

SRC = ./src/main.c \
	./bootstrap.S
OBJ = $(patsubst %.S,%.o,$(patsubst %.c,%.o,$(SRC)))


# TMP FILE
ELF_FILE = ./project.elf
BIN_FILE = ./project.bin


all: $(BIN_FILE)

# Compile
%.o: %.S
	@arm-none-eabi-gcc $(CFLAGS) -c $< -o $@

%.o: %.c
	@arm-none-eabi-gcc $(CFLAGS) -c $< -o $@

$(BIN_FILE): $(OBJ)
	@arm-none-eabi-gcc $(CFLAGS) -T $(GBA_LINKER) -o $(ELF_FILE) $(OBJ)
	@arm-none-eabi-objcopy -O binary $(ELF_FILE) $(BIN_FILE)
	@$(CARTRIDGE) hdr gen -o $(GBA_FILE) -b $(BIN_FILE)

clean:
	@rm -f $(OBJ)
	@echo "tmp file cleaned"

fclean: clean
	@rm -f $(ELF_FILE)
	@rm -f $(BIN_FILE)
	@echo "cleaned"

.PHONY: all
