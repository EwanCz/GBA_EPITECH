.text
.global _bootstrap
//---
// Code area
//---

_bootstrap:
	// setup the stack pointer
	ldr r13, =hw_wram_stack_addr
	ldr r13, [r13]

	// bulllshit
	mov r0, #1
	mov r1, #2
	mov r2, #3

	// call main
	b main

.balign 4
hw_wram_stack_addr:
 .long 0x03007F00
