// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// _rt0_amd64_hurd is the ELF entry point for hurd/amd64 executables.
// It delegates initialization to glibc's __libc_start_main, which initializes
// Hurd and Mach state before invoking _rt0_amd64_hurd_main(argc, argv, envp).
TEXT _rt0_amd64_hurd(SB),NOSPLIT|NOFRAME,$-8
	XORQ	BP, BP
	MOVQ	DX, R9		// rtld_fini
	POPQ	SI		// argc
	MOVQ	SP, DX		// argv
	ANDQ	$~15, SP
	PUSHQ	AX		// alignment padding
	PUSHQ	SP		// stack_end (7th argument)
	XORL	R8, R8		// fini = nil
	XORL	CX, CX		// init = nil
	LEAQ	_rt0_amd64_hurd_main<>(SB), DI
	MOVQ	$libc___libc_start_main(SB), AX
	CALL	AX
	HLT

TEXT _rt0_amd64_hurd_main<>(SB),NOSPLIT,$-8
	JMP	runtime·rt0_go(SB)

TEXT _rt0_amd64_hurd_lib(SB),NOSPLIT,$0
	JMP	_rt0_amd64_lib(SB)
