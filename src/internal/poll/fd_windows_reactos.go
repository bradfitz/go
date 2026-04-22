// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build windows

// ReactOS/XP-specific helpers for making fd_windows.go's cancellation path
// usable when CancelIoEx (Vista+) is not exported.

package poll

import (
	"sync"
	"syscall"
)

var (
	cancelIoExCheckOnce sync.Once
	cancelIoExExists    bool

	// shutdownProc is ws2_32!shutdown, used to forcibly abort a socket
	// when we can't CancelIoEx and the fd is being closed anyway.
	shutdownDLL  = syscall.NewLazyDLL("ws2_32.dll")
	shutdownProc = shutdownDLL.NewProc("shutdown")
)

func cancelIoExAvailable() bool {
	cancelIoExCheckOnce.Do(func() {
		k32 := syscall.NewLazyDLL("kernel32.dll")
		cancelIoExExists = k32.NewProc("CancelIoEx").Find() == nil
	})
	return cancelIoExExists
}

// closesocketForceAbort is called from waitIO's close path on systems
// without CancelIoEx. We SHUT the socket down (not close - that would
// race with destroy()). Shutdown causes pending recv/accept to
// complete with an error; the IOCP delivers the completion packet and
// netpoll wakes waiters.
func closesocketForceAbort(h syscall.Handle) {
	syscall.SyscallN(shutdownProc.Addr(), uintptr(h), 2 /*SD_BOTH*/)
}
