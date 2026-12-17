/* custom linker script in order to generate a GameBoyAdvance binary */
OUTPUT_FORMAT("elf32-littlearm", "elf32-bigarm", "elf32-littlearm")
OUTPUT_ARCH(arm)
ENTRY(_bootstrap)
/* address only the cartridge memory area
 * @notes:
 * - skip the cartridge header
 * - other memory area will be cover soon.. */

MEMORY {

 /* position de stack = 0x03007F00. 30k de place. 0x7F00 en octect*/

 /* Rom position*/
 rom (rx) : ORIGIN = 0x080000c0, LENGTH = 32M
}


/* aggressively keep code binary and force it to be located at the start of the ROM
*/
SECTIONS {

 .text : {
	 KEEP(*bootstrap.o(.text)); /* bootstrap at the start of the rom */
	 KEEP(*(.text));
 } > rom

 .rodata : {
	 KEEP(*(.rodata));
 } > rom
 _end_rom = .;

 __TEXT_SIZE = SIZEOF(.text);
 __RODATA_SIZE = SIZEOF(.rodata);
 __ROM_SIZE = _end_rom - ORIGIN(rom);
}
