// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

const (
	_EINTR     = 0x40000004
	_EBADF     = 0x40000009
	_EAGAIN    = 0x40000023
	_ENOMEM    = 0x4000000c
	_EFAULT    = 0x4000000e
	_EBUSY     = 0x40000010
	_EINVAL    = 0x40000016
	_ENOSYS    = 0x4000004e
	_ETIMEDOUT = 0x4000003c

	_PROT_NONE  = 0x0
	_PROT_EXEC  = 0x1
	_PROT_WRITE = 0x2
	_PROT_READ  = 0x4

	_MAP_PRIVATE = 0x0
	_MAP_ANON    = 0x2
	_MAP_SHARED  = 0x10
	_MAP_FIXED   = 0x100

	_MADV_NORMAL   = 0x0
	_MADV_DONTNEED = 0x4

	_O_RDONLY   = 0x1
	_O_WRONLY   = 0x2
	_O_RDWR     = 0x3
	_O_NONBLOCK = 0x8
	_O_CREAT    = 0x10
	_O_TRUNC    = 0x10000
	_O_CLOEXEC  = 0x400000

	_F_GETFD = 0x1
	_F_GETFL = 0x3
	_F_SETFL = 0x4

	_CLOCK_REALTIME  = 0
	_CLOCK_MONOTONIC = 1

	__SC_PAGESIZE         = 30
	__SC_NPROCESSORS_ONLN = 84

	_PTHREAD_CREATE_JOINABLE = 0
	_PTHREAD_CREATE_DETACHED = 1

	_POLLIN  = 0x1
	_POLLPRI = 0x2
	_POLLOUT = 0x4
	_POLLERR = 0x8
	_POLLHUP = 0x10

	_NSIG = 33

	_SIGHUP    = 1
	_SIGINT    = 2
	_SIGQUIT   = 3
	_SIGILL    = 4
	_SIGTRAP   = 5
	_SIGABRT   = 6
	_SIGEMT    = 7
	_SIGFPE    = 8
	_SIGKILL   = 9
	_SIGBUS    = 10
	_SIGSEGV   = 11
	_SIGSYS    = 12
	_SIGPIPE   = 13
	_SIGALRM   = 14
	_SIGTERM   = 15
	_SIGURG    = 16
	_SIGSTOP   = 17
	_SIGTSTP   = 18
	_SIGCONT   = 19
	_SIGCHLD   = 20
	_SIGTTIN   = 21
	_SIGTTOU   = 22
	_SIGIO     = 23
	_SIGXCPU   = 24
	_SIGXFSZ   = 25
	_SIGVTALRM = 26
	_SIGPROF   = 27
	_SIGWINCH  = 28
	_SIGINFO   = 29
	_SIGUSR1   = 30
	_SIGUSR2   = 31
	_SIGLOST   = 32

	_SIG_BLOCK   = 1
	_SIG_UNBLOCK = 2
	_SIG_SETMASK = 3

	_SA_ONSTACK   = 0x1
	_SA_RESTART   = 0x2
	_SA_RESETHAND = 0x4
	_SA_NOCLDSTOP = 0x8
	_SA_NODEFER   = 0x10
	_SA_SIGINFO   = 0x40

	_SS_ONSTACK = 0x1
	_SS_DISABLE = 0x4

	_SI_USER = 0

	_BUS_ADRALN = 1
	_BUS_ADRERR = 2
	_BUS_OBJERR = 3

	_SEGV_MAPERR = 1
	_SEGV_ACCERR = 2

	_FPE_INTDIV = 1
	_FPE_INTOVF = 2
	_FPE_FLTDIV = 3
	_FPE_FLTOVF = 4
	_FPE_FLTUND = 5
	_FPE_FLTRES = 6
	_FPE_FLTINV = 7
	_FPE_FLTSUB = 8

	_ITIMER_REAL    = 0
	_ITIMER_VIRTUAL = 1
	_ITIMER_PROF    = 2

	_MAXHOSTNAMELEN = 256
)

type sigset uint64

type sigactiont struct {
	sa_handler uintptr
	sa_mask    sigset
	sa_flags   int32
	_pad       int32
}

type stackt struct {
	ss_sp    *byte
	ss_size  uintptr
	ss_flags int32
	_pad     int32
}

type siginfo struct {
	si_signo int32
	si_errno int32
	si_code  int32
	_pad0    int32
	_pad1    uintptr
	si_addr  uintptr
	_pad2    [3]uintptr
}

// sigcontext matches Hurd's struct sigcontext in <bits/sigcontext.h> (328 bytes).
type sigcontext struct {
	sc_onstack    int32
	_pad0         int32
	sc_mask       sigset
	sc_reply_port uint32
	sc_intr_port  uint32
	sc_error      int32
	sc_pad1       int32
	sc_r8         int64
	sc_r9         int64
	sc_r10        int64
	sc_r11        int64
	sc_r12        int64
	sc_r13        int64
	sc_r14        int64
	sc_r15        int64
	sc_rdi        int64
	sc_rsi        int64
	sc_rbp        int64
	sc_rsp        int64
	sc_rbx        int64
	sc_rdx        int64
	sc_rcx        int64
	sc_rax        int64
	sc_rip        int64
	sc_cs         int32
	_pad2         int32
	sc_rfl        int64
	sc_ursp       int64
	sc_ss         int32
	sc_pad2       int32
	_fpu          [128]byte
}

type timespec struct {
	tv_sec  int64
	tv_nsec int64
}

//go:nosplit
func (ts *timespec) setNsec(ns int64) {
	ts.tv_sec = ns / 1e9
	ts.tv_nsec = ns % 1e9
}

type timeval struct {
	tv_sec  int64
	tv_usec int64
}

func (tv *timeval) set_usec(x int32) {
	tv.tv_usec = int64(x)
}

type itimerval struct {
	it_interval timeval
	it_value    timeval
}

type pthread uint64

type pthreadattr struct {
	_ [48]byte
}

type semt struct {
	_ [24]byte
}

type pollfd struct {
	fd      int32
	events  int16
	revents int16
}
