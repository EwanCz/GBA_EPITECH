.text
.global _bootstrap
//---
// Code area
//---

_bootstrap:
	ldr r0, [r13]

	// setup the stack pointer
	ldr r13, =hw_wram_stack_addr
	ldr r13, [r13]

	push {fp, lr}

	ldr r1, [r14]
	// call main
	bl main

	nop
	nop

 // Waiting loop of death
death_loop:
	 b death_loop
	 nop

.balign 4
hw_wram_stack_addr:
 .long 0x03007F00
