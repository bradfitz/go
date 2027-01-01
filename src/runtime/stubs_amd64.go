// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"internal/abi"
	"unsafe"
)

// Called from compiled code; declared for vet; do NOT call from Go.
func gcWriteBarrierCX()
func gcWriteBarrierDX()
func gcWriteBarrierBX()
func gcWriteBarrierBP()
func gcWriteBarrierSI()
func gcWriteBarrierR8()
func gcWriteBarrierR9()

// stackcheck checks that SP is in range [g->stack.lo, g->stack.hi).
func stackcheck()

// Called from assembly only; declared for go vet.
func settls() // argument in DI

// Retpolines, used by -spectre=ret flag in cmd/asm, cmd/compile.
func retpolineAX()
func retpolineCX()
func retpolineDX()
func retpolineBX()
func retpolineBP()
func retpolineSI()
func retpolineDI()
func retpolineR8()
func retpolineR9()
func retpolineR10()
func retpolineR11()
func retpolineR12()
func retpolineR13()
func retpolineR14()
func retpolineR15()

//go:linknamestd asmcgocall_no_g
//go:noescape
func asmcgocall_no_g(fn, arg unsafe.Pointer)

//go:systemstack
func asmcgocall_landingpad()

// Used by reflectcall and the reflect package.
//
// Spills/loads arguments in registers to/from an internal/abi.RegArgs
// respectively. Does not follow the Go ABI.
//
//go:linknamestd spillArgs
func spillArgs()

//go:linknamestd unspillArgs
func unspillArgs()

// getfp returns the frame pointer register of its caller or 0 if not implemented.
// TODO: Make this a compiler intrinsic
func getfp() uintptr

// Outlined register-spill morestack stubs in asm_amd64.s.
func morestack_stub()
func morestack_unspill()
func morestack_r1()
func morestack_r2()
func morestack_r3()
func morestack_r4()
func morestack_r5()
func morestack_r6()
func morestack_r7()
func morestack_r8()
func morestack_r9()
func morestack_noctxt_r1()
func morestack_noctxt_r2()
func morestack_noctxt_r3()
func morestack_noctxt_r4()
func morestack_noctxt_r5()
func morestack_noctxt_r6()
func morestack_noctxt_r7()
func morestack_noctxt_r8()
func morestack_noctxt_r9()

// morestackUnspillSize is the exact byte length of runtime.morestack_unspill
// (9 5-byte MOVQ disp8(SP), reg instructions followed by 1-byte RET).
const morestackUnspillSize = 9*5 + 1

// isMorestackUnspill reports whether pc lies within runtime.morestack_unspill.
//
//go:nosplit
func isMorestackUnspill(pc uintptr) bool {
	start := abi.FuncPCABI0(morestack_unspill)
	return pc >= start && pc < start+morestackUnspillSize
}
