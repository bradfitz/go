// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"
#include "cgo/abi_amd64.h"

// runtime·settls is needed by asm_amd64.s, though ld-x86-64.so.1 already sets FS.
TEXT runtime·settls(SB),NOSPLIT,$0
	RET

// runtime·miniterrno caches the per-thread errno pointer returned by __errno_location.
// It is called via runtime·asmcgocall from osinit and minit using the C calling convention.
TEXT runtime·miniterrno(SB),NOSPLIT,$0
	// asmcgocall passes the function pointer (__errno_location) in DI.
	// Auto frame-pointer push aligns SP to 16 bytes before CALL.
	CALL	DI
	get_tls(CX)
	MOVQ	g(CX), BX
	MOVQ	g_m(BX), BX
	MOVQ	AX, (m_mOS+mOS_perrno)(BX)
	RET

// runtime·asmsysvicall6 invokes a C library function with up to 6 integer arguments.
// It is called via runtime·asmcgocall using the C calling convention with *libcall in DI.
TEXT runtime·asmsysvicall6(SB),NOSPLIT,$0
	PUSHQ	DI			// save *libcall for return handling
	SUBQ	$8, SP			// keep SP 16-byte aligned before CALL (auto PUSHQ BP + PUSHQ DI + SUBQ 8)

	MOVQ	libcall_fn(DI), R11
	MOVQ	libcall_args(DI), R10
	MOVQ	libcall_n(DI), AX

	get_tls(CX)
	MOVQ	g(CX), BX
	CMPQ	BX, $0
	JEQ	skiperrno1
	MOVQ	g_m(BX), BX
	MOVQ	(m_mOS+mOS_perrno)(BX), DX
	CMPQ	DX, $0
	JEQ	skiperrno1
	MOVL	$0, 0(DX)

skiperrno1:
	CMPQ	R10, $0
	JEQ	skipargs
	CMPQ	AX, $0
	JEQ	skipargs
	MOVQ	0(R10), DI
	CMPQ	AX, $1
	JLE	skipargs
	MOVQ	8(R10), SI
	CMPQ	AX, $2
	JLE	skipargs
	MOVQ	16(R10), DX
	CMPQ	AX, $3
	JLE	skipargs
	MOVQ	24(R10), CX
	CMPQ	AX, $4
	JLE	skipargs
	MOVQ	32(R10), R8
	CMPQ	AX, $5
	JLE	skipargs
	MOVQ	40(R10), R9
skipargs:
	// Zero AL for SysV AMD64 variadic functions (no XMM varargs).
	XORL	AX, AX
	CALL	R11

	ADDQ	$8, SP
	POPQ	DI
	MOVQ	AX, libcall_r1(DI)
	MOVQ	DX, libcall_r2(DI)

	get_tls(CX)
	MOVQ	g(CX), BX
	CMPQ	BX, $0
	JEQ	skiperrno2
	MOVQ	g_m(BX), BX
	MOVQ	(m_mOS+mOS_perrno)(BX), AX
	CMPQ	AX, $0
	JEQ	skiperrno2
	MOVL	0(AX), AX
	MOVQ	AX, libcall_err(DI)

skiperrno2:
	RET

// runtime·tstart_sysvicall is the pthread start routine for new OS threads.
// It is called with C calling convention with newm in DI.
TEXT runtime·tstart_sysvicall(SB),NOSPLIT,$0
	PUSH_REGS_HOST_TO_ABI0()

	MOVQ	m_g0(DI), DX		// g0

	// Point TLS at g0 and link g0 to m.
	get_tls(BX)
	MOVQ	DX, g(BX)
	MOVQ	DI, g_m(DX)

	// Layout the g0 stack inside the pthread stack.
	MOVQ	SP, AX
	MOVQ	AX, (g_stack+stack_hi)(DX)
	SUBQ	$(0x100000), AX		// 1 MiB usable stack within the 2 MiB pthread stack
	MOVQ	AX, (g_stack+stack_lo)(DX)
	ADDQ	$const_stackGuard, AX
	MOVQ	AX, g_stackguard0(DX)
	MOVQ	AX, g_stackguard1(DX)

	CLD

	CALL	runtime·stackcheck(SB)
	CALL	runtime·mstart(SB)

	POP_REGS_HOST_TO_ABI0()
	XORL	AX, AX
	RET

// runtime·sigtramp is registered as the Hurd legacy signal handler:
//   void handler(int sig, long code, struct sigcontext *sc)
// It preserves C callee-saved registers and M's libcall/scratch/errno state.
TEXT runtime·sigtramp(SB),NOSPLIT|TOPFRAME|NOFRAME,$0
	SUBQ	$168, SP
	MOVQ	BX, 24(SP)
	MOVQ	BP, 32(SP)
	MOVQ	R12, 40(SP)
	MOVQ	R13, 48(SP)
	MOVQ	R14, 56(SP)
	MOVQ	R15, 64(SP)

	get_tls(BX)
	MOVQ	g(BX), R10
	CMPQ	R10, $0
	JNE	allgood

	MOVQ	DI, 0(SP)
	MOVQ	SI, 8(SP)
	MOVQ	DX, 16(SP)
	CALL	runtime·sigtrampgoHurd(SB)
	JMP	exit

allgood:
	// Save m->libcall, m->scratch, and thread errno across the signal handler.
	MOVQ	g_m(R10), BP
	LEAQ	(m_mOS+mOS_libcall)(BP), R11
	MOVQ	libcall_fn(R11), R10
	MOVQ	R10, 72(SP)
	MOVQ	libcall_args(R11), R10
	MOVQ	R10, 80(SP)
	MOVQ	libcall_n(R11), R10
	MOVQ	R10, 88(SP)
	MOVQ	libcall_r1(R11), R10
	MOVQ	R10, 152(SP)
	MOVQ	libcall_r2(R11), R10
	MOVQ	R10, 160(SP)

	LEAQ	(m_mOS+mOS_scratch)(BP), R11
	MOVQ	0(R11), R10
	MOVQ	R10, 96(SP)
	MOVQ	8(R11), R10
	MOVQ	R10, 104(SP)
	MOVQ	16(R11), R10
	MOVQ	R10, 112(SP)
	MOVQ	24(R11), R10
	MOVQ	R10, 120(SP)
	MOVQ	32(R11), R10
	MOVQ	R10, 128(SP)
	MOVQ	40(R11), R10
	MOVQ	R10, 136(SP)

	MOVQ	(m_mOS+mOS_perrno)(BP), R10
	CMPQ	R10, $0
	JEQ	noerrno1
	MOVL	0(R10), R10
	MOVQ	R10, 144(SP)
noerrno1:

	MOVQ	DI, 0(SP)
	MOVQ	SI, 8(SP)
	MOVQ	DX, 16(SP)
	CALL	runtime·sigtrampgoHurd(SB)

	get_tls(BX)
	MOVQ	g(BX), BP
	MOVQ	g_m(BP), BP
	LEAQ	(m_mOS+mOS_libcall)(BP), R11
	MOVQ	72(SP), R10
	MOVQ	R10, libcall_fn(R11)
	MOVQ	80(SP), R10
	MOVQ	R10, libcall_args(R11)
	MOVQ	88(SP), R10
	MOVQ	R10, libcall_n(R11)
	MOVQ	152(SP), R10
	MOVQ	R10, libcall_r1(R11)
	MOVQ	160(SP), R10
	MOVQ	R10, libcall_r2(R11)

	LEAQ	(m_mOS+mOS_scratch)(BP), R11
	MOVQ	96(SP), R10
	MOVQ	R10, 0(R11)
	MOVQ	104(SP), R10
	MOVQ	R10, 8(R11)
	MOVQ	112(SP), R10
	MOVQ	R10, 16(R11)
	MOVQ	120(SP), R10
	MOVQ	R10, 24(R11)
	MOVQ	128(SP), R10
	MOVQ	R10, 32(R11)
	MOVQ	136(SP), R10
	MOVQ	R10, 40(R11)

	MOVQ	(m_mOS+mOS_perrno)(BP), R11
	CMPQ	R11, $0
	JEQ	exit
	MOVQ	144(SP), R10
	MOVL	R10, 0(R11)

exit:
	MOVQ	24(SP), BX
	MOVQ	32(SP), BP
	MOVQ	40(SP), R12
	MOVQ	48(SP), R13
	MOVQ	56(SP), R14
	MOVQ	64(SP), R15
	ADDQ	$168, SP
	RET

TEXT runtime·sigfwd(SB),NOSPLIT,$0-32
	MOVQ	fn+0(FP), AX
	MOVL	sig+8(FP), DI
	MOVQ	info+16(FP), SI
	MOVQ	ctx+24(FP), DX
	MOVQ	SP, BX			// callee-saved
	ANDQ	$~15, SP		// align for SysV AMD64 ABI
	CALL	AX
	MOVQ	BX, SP
	RET

// runtime·usleep1 sleeps for usec microseconds on the OS stack.
TEXT runtime·usleep1(SB),NOSPLIT,$0
	MOVL	usec+0(FP), DI
	MOVQ	$usleep2<>(SB), AX

	get_tls(R15)
	MOVQ	g(R15), R13
	CMPQ	R13, $0
	JE	noswitch
	MOVQ	g_m(R13), R13
	CMPQ	R13, $0
	JE	noswitch

	MOVQ	m_g0(R13), R14
	CMPQ	g(R15), R14
	JNE	switch
	CALL	AX
	RET

switch:
	MOVQ	(g_sched+gobuf_sp)(R14), R14
	MOVQ	SP, -8(R14)
	LEAQ	-8(R14), SP
	CALL	AX
	MOVQ	0(SP), SP
	RET

noswitch:
	CALL	AX
	RET

// usleep2 runs on the OS stack with microseconds in DI.
TEXT usleep2<>(SB),NOSPLIT,$0
	MOVQ	SP, BX
	ANDQ	$~15, SP
	MOVQ	$libc_usleep(SB), AX
	CALL	AX
	MOVQ	BX, SP
	RET

// runtime·osyield1 yields the CPU on the OS stack.
TEXT runtime·osyield1(SB),NOSPLIT,$0
	MOVQ	SP, BX
	ANDQ	$~15, SP
	MOVQ	$libc_sched_yield(SB), AX
	CALL	AX
	MOVQ	BX, SP
	RET
