// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import "unsafe"

type sigctxt struct {
	info *siginfo
	ctxt unsafe.Pointer
}

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) regs() *sigcontext {
	return (*sigcontext)(c.ctxt)
}

func (c *sigctxt) rax() uint64 { return uint64(c.regs().sc_rax) }
func (c *sigctxt) rbx() uint64 { return uint64(c.regs().sc_rbx) }
func (c *sigctxt) rcx() uint64 { return uint64(c.regs().sc_rcx) }
func (c *sigctxt) rdx() uint64 { return uint64(c.regs().sc_rdx) }
func (c *sigctxt) rdi() uint64 { return uint64(c.regs().sc_rdi) }
func (c *sigctxt) rsi() uint64 { return uint64(c.regs().sc_rsi) }
func (c *sigctxt) rbp() uint64 { return uint64(c.regs().sc_rbp) }
func (c *sigctxt) rsp() uint64 { return uint64(c.regs().sc_ursp) }
func (c *sigctxt) r8() uint64  { return uint64(c.regs().sc_r8) }
func (c *sigctxt) r9() uint64  { return uint64(c.regs().sc_r9) }
func (c *sigctxt) r10() uint64 { return uint64(c.regs().sc_r10) }
func (c *sigctxt) r11() uint64 { return uint64(c.regs().sc_r11) }
func (c *sigctxt) r12() uint64 { return uint64(c.regs().sc_r12) }
func (c *sigctxt) r13() uint64 { return uint64(c.regs().sc_r13) }
func (c *sigctxt) r14() uint64 { return uint64(c.regs().sc_r14) }
func (c *sigctxt) r15() uint64 { return uint64(c.regs().sc_r15) }

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) rip() uint64 { return uint64(c.regs().sc_rip) }

func (c *sigctxt) rflags() uint64  { return uint64(c.regs().sc_rfl) }
func (c *sigctxt) cs() uint64      { return uint64(c.regs().sc_cs) }
func (c *sigctxt) fs() uint64      { return 0 }
func (c *sigctxt) gs() uint64      { return 0 }
func (c *sigctxt) sigcode() uint64 { return uint64(c.info.si_code) }
func (c *sigctxt) sigaddr() uint64 { return uint64(c.info.si_addr) }

func (c *sigctxt) set_rip(x uint64)     { c.regs().sc_rip = int64(x) }
func (c *sigctxt) set_rsp(x uint64)     { c.regs().sc_ursp = int64(x) }
func (c *sigctxt) set_sigcode(x uint64) { c.info.si_code = int32(x) }
func (c *sigctxt) set_sigaddr(x uint64) { c.info.si_addr = uintptr(x) }

// sigtrampgoHurd bridges Hurd's legacy (sig, code, *sigcontext) signal ABI to sigtrampgo.
// Hurd's SA_SIGINFO trampoline does not copy ucontext edits back to sigcontext on return,
// so we register without SA_SIGINFO and synthesize a siginfo from code and sc_error.
//
//go:nosplit
//go:nowritebarrierrec
func sigtrampgoHurd(sig uint32, code uintptr, sc *sigcontext) {
	var info siginfo
	info.si_signo = int32(sig)
	switch sig {
	case _SIGSEGV:
		if sc != nil && sc.sc_error != 0 {
			if sc.sc_error == 2 {
				info.si_code = _SEGV_ACCERR
			} else {
				info.si_code = _SEGV_MAPERR
			}
			info.si_addr = code
		} else {
			info.si_code = _SI_USER
		}
	case _SIGBUS:
		if sc != nil && sc.sc_error != 0 {
			info.si_code = _BUS_ADRERR
			info.si_addr = code
		} else {
			info.si_code = _SI_USER
		}
	case _SIGFPE:
		// Map Hurd legacy FPE codes (bits/sigcontext.h) to POSIX SI codes.
		switch code {
		case 1:
			info.si_code = _FPE_INTOVF
		case 2:
			info.si_code = _FPE_INTDIV
		case 3:
			info.si_code = _FPE_FLTOVF
		case 4:
			info.si_code = _FPE_FLTDIV
		case 5:
			info.si_code = _FPE_FLTUND
		default:
			if sc != nil && sc.sc_error != 0 {
				info.si_code = _FPE_FLTINV
			} else {
				info.si_code = _SI_USER
			}
		}
	case _SIGILL:
		// GNU Mach delivers x86-64 non-canonical address #GP faults as SIGILL
		// with code == 0 (unlike genuine #UD which uses ILL_INVOPR_FAULT == 1).
		// Translate to SIGSEGV when SetPanicOnFault is active on the faulting goroutine.
		if code == 0 {
			if gp := getg(); gp != nil && gp.paniconfault {
				sig = _SIGSEGV
				info.si_signo = int32(_SIGSEGV)
				info.si_code = _SEGV_MAPERR
				info.si_addr = 0
				break
			}
		}
		info.si_code = int32(code)
	default:
		info.si_code = _SI_USER
	}
	sigtrampgo(sig, (*siginfo)(noescape(unsafe.Pointer(&info))), unsafe.Pointer(sc))
}
