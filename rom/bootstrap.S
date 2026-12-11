.text
.global _bootstrap
//---
// Code area
//---

_bootstrap:
	// setup the stack pointer
	ldr r13, =hw_wram_stack_addr
	ldr r13, [r13]

	// call main
	b main

.balign 4
hw_wram_stack_addr:
 .long 0x03007F00
